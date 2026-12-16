package floats

import (
	"fmt"
	"math"

	"github.com/puellanivis/math/bits/v2"
)

var _ = fmt.Print
var _ = bits.UintSize

type anyFloat[SPEC spec[D], D bits.Uint[D]] interface {
	~struct {
		datum D
		spec  SPEC
	}
	bits() D
}

func bWrap[F anyFloat[SPEC, D], SPEC spec[D], D bits.Uint[D]](bits D) F {
	return F{datum: bits}
}

func bOpUnary[F anyFloat[SPEC, D], SPEC spec[D], D bits.Uint[D]](x F, f func(SPEC, D) D) F {
	var spec SPEC
	return bWrap[F](f(spec, x.bits()))
}

func bOpUnaryAny[F anyFloat[SPEC, D], SPEC spec[D], D bits.Uint[D], R any](x F, f func(SPEC, D) R) R {
	var spec SPEC
	return f(spec, x.bits())
}

func bOpUnaryAny2[F anyFloat[SPEC, D], SPEC spec[D], D bits.Uint[D], R1, R2 any](x F, f func(SPEC, D) (R1, R2)) (R1, R2) {
	var spec SPEC
	return f(spec, x.bits())
}

func bOpBinary[F anyFloat[SPEC, D], SPEC spec[D], D bits.Uint[D]](x, y F, f func(SPEC, D, D) D) F {
	var spec SPEC
	return bWrap[F](f(spec, x.bits(), y.bits()))
}

func bOpBinaryAny[F anyFloat[SPEC, D], SPEC spec[D], D bits.Uint[D], R any](x, y F, f func(SPEC, D, D) R) R {
	var spec SPEC
	return f(spec, x.bits(), y.bits())
}

func bOpTrinary[F anyFloat[SPEC, D], SPEC spec[D], D bits.Uint[D]](x, y, z F, f func(SPEC, D, D, D) D) F {
	var spec SPEC
	return bWrap[F](f(spec, x.bits(), y.bits(), z.bits()))
}

func bOpTrinaryAny[F anyFloat[SPEC, D], SPEC spec[D], D bits.Uint[D], R any](x, y, z F, f func(SPEC, D, D, D) R) R {
	var spec SPEC
	return f(spec, x.bits(), y.bits(), z.bits())
}

func signMag[SPEC spec[D], D bits.Uint[D]](spec SPEC, x D) (sign bool, mag D) {
	return spec.sign(x), spec.mag(x)
}

func classify[SPEC spec[D], D bits.Uint[D]](spec SPEC, mag D) (isZero, isInf, isNaN bool) {
	if mag.Lt(spec.expMask()) {
		return mag.IsZero(), false, false
	}

	if mag.Eq(spec.expMask()) {
		return false, true, false
	}

	return false, false, true
}

func isInf[SPEC spec[D], D bits.Uint[D]](spec SPEC, x D, sign int) bool {
	sx, mag := signMag(spec, x)

	_, inf, _ := classify(spec, mag)
	switch {
	case sign < 0:
		return inf && sx
	case sign > 0:
		return inf && !sx
	default:
		return inf
	}
}

func isNaN[SPEC spec[D], D bits.Uint[D]](spec SPEC, x D) bool {
	_, _, nan := classify(spec, spec.mag(x))

	return nan
}

func decomp[SPEC spec[D], D bits.Uint[D]](spec SPEC, mag D) (exp D, mant D) {
	return spec.exp(mag), spec.mantBits(mag)
}

func expMant[SPEC spec[D], D bits.Uint[D]](spec SPEC, mag D) (exp int, mant D) {
	return max(spec.exp(mag).Int(), 1), spec.mant(mag)
}

func normExpMant[SPEC spec[D], D bits.Uint[D]](spec SPEC, mag D) (exp int, mant D) {
	if mag.IsZero() {
		return 1, mag
	}

	exp, mant = expMant(spec, mag)

	if i := bits.LeadingZeros(mant); i > 0 {
		// Sub-normal: shift the largest set bit to the MSB, and adjust exponent accordingly.
		return exp - i, mant.Shl(i)
	}

	return exp, mant
}

func ilogb[SPEC spec[D], D bits.Uint[D]](spec SPEC, mag D) int {
	if mag.IsZero() {
		return math.MinInt32
	}

	if mag.Gte(spec.expMask()) {
		return math.MaxInt32
	}

	exp, _ := normExpMant(spec, mag)
	return exp - spec.expBias()
}

func encode[SPEC spec[D], D bits.Uint[D]](spec SPEC, sign bool, exp int, mant D) D {
	datum := mant.Shr(spec.guardBits()) // leave the implied bit in the LSB of the exponent.

	// If exp == 1, then the implicit bit of the mantissa is already the correct exponent value.
	if exp > 1 {
		exp = min(exp, spec.expMax())

		datum = datum.And(spec.mantMask()) // Clear the top bit of mantissa as it is implied.
		datum = datum.Or(bits.To[D](exp).Shl(spec.expShift()))
	}

	return maybeSign(spec, sign, datum)
}

func rndEncode[SPEC spec[D], D bits.Uint[D]](rnd RoundingMode, spec SPEC, sign bool, exp int, mant D) D {
	if exp < 1 {
		// underflow into subnorm.
		mant = rndShr(mant, 1-exp)
		exp = 1
	}

	if !mant.Test(spec.implicitBit()) {
		exp, mant = renorm(spec, exp, mant)
	}

	if exp >= spec.expMax() {
		// EXCEPTION: overflow
		return spec.inf(sign)
	}

	x := encode(spec, sign, exp, mant)
	return applyRounding(rnd, spec, sign, mant, x)
}

func maybeSign[SPEC spec[D], D bits.Uint[D]](spec SPEC, sign bool, datum D) D {
	if sign {
		return datum.Or(spec.signMask())
	}

	return datum
}

func castShr[DT bits.Uint[DT], DF bits.Uint[DF]](from DF, k int) DT {
	// We’re scaling down, cast after the shift or we will clip out the part we need.
	to := bits.Cast[DT](from.Shr(k))

	if from.Test(bits.Pow2m1[DF](k)) {
		// We're shifting out some non-zero values.
		// Assert the LSB of gMant for more accurate rounding.
		return to.Or(bits.To[DT](1))
	}

	return to
}

func rndShr[D bits.Uint[D]](x D, k int) D {
	return castShr[D](x, k)
}

func convert[RND RoundingMode, TO spec[DT], FROM spec[DF], DT bits.Uint[DT], DF bits.Uint[DF]](specF FROM, src DF) DT {
	var specT TO

	sign, mag := signMag(specF, src)

	zero, inf, nan := classify(specF, mag)

	switch {
	case zero:
		if sign {
			return specT.signMask()
		}

		var zero DT
		return zero

	case inf:
		return specT.inf(sign)
	}

	exp, fMant := normExpMant(specF, mag) // specF.mant(mag)

	var gMant DT
	if Δw := specT.width() - specF.width(); Δw < 0 {
		gMant = castShr[DT](fMant, -Δw)

	} else {
		// We’re scaling up, cast before the shift or we will shift the whole thing into the bitbucket.
		gMant = bits.Cast[DT](fMant).Shl(Δw)
	}

	if nan {
		// When converting up to a larger data-type and back down,
		// we should preserve the NaN payload as much as possible.

		datum := rndShr(gMant, specT.guardBits()) // leave the implied bit in the LSB of the exponent.
		datum = datum.Or(specT.expMask())         // no need to clear implicit bit, Or(expMask) sets it.

		return maybeSign(specT, sign, datum)
	}

	exp += specT.expBias() - specF.expBias()

	var rnd RND
	return rndEncode(rnd, specT, sign, exp, gMant)
}

func fisign[SPEC spec[D], D bits.Uint[D]](spec SPEC, x D) (int, bool) {
	sign, mag := signMag(spec, x)

	zero, _, nan := classify(spec, mag)
	switch {
	case zero:
		return 0, true
	case nan:
		return 0, false
	case sign:
		return -1, true
	default:
		return 1, true
	}
}

func fsign[SPEC spec[D], D bits.Uint[D]](spec SPEC, x D) D {
	sign, mag := signMag(spec, x)

	zero, _, nan := classify(spec, mag)

	switch {
	case nan:
		return x
	case zero:
		return mag // ±0 → +0
	default:
		return maybeSign(spec, sign, spec.one())
	}
}

func fsignbit[SPEC spec[D], D bits.Uint[D]](spec SPEC, x D) bool {
	return spec.sign(x)
}

func fabs[SPEC spec[D], D bits.Uint[D]](spec SPEC, x D) D {
	return x.AndNot(spec.signMask())
}

func fneg[SPEC spec[D], D bits.Uint[D]](spec SPEC, x D) D {
	return x.Xor(spec.signMask())
}

func fcopysign[SPEC spec[D], D bits.Uint[D]](spec SPEC, x, sign D) D {
	return bits.MaskInsert(x, sign, spec.signMask())
}

func renormXPrec[SPEC spec[D], D bits.Uint[D]](spec SPEC, exp int, mant, lo D) (int, D) {
	lz := bits.LeadingZeros(mant)
	switch lz {
	case 0:
		return exp, mant // nothing to renorm

	case spec.width():
		return renorm(spec, exp-lz, lo)
	}

	lz = min(lz, exp-1)

	return exp - lz, mant.Shl(lz).Or(lo.Shr(spec.width() - lz))
}

func renorm[SPEC spec[D], D bits.Uint[D]](spec SPEC, exp int, mant D) (int, D) {
	lz := bits.LeadingZeros(mant)
	switch lz {
	case 0:
		return exp, mant // nothing to renorm

	case spec.width():
		var zero D
		return 1, zero
	}

	lz = min(lz, exp-1)

	if lz < 1 {
		return 1, rndShr(mant, -lz)
	}

	return exp - lz, mant.Shl(lz)
}

func fnextUp[SPEC spec[D], D bits.Uint[D]](spec SPEC, x D) D {
	sign, mag := signMag(spec, x)
	zero, inf, nan := classify(spec, mag)

	switch {
	case nan:
		return x
	case zero:
		return bits.To[D](1) // ±0 → positive smallest non-zero float.
	case sign:
		if mag.Eq(bits.To[D](1)) {
			var zero D
			return zero // negative smallest non-zero float → +0.
		}
		return x.Dec(1) // within: -∞ → negative max float.
	case inf:
		return x // +∞ → +∞
	default:
		return x.Inc(1) // within: positive max float → +∞
	}
}

func fnextDown[SPEC spec[D], D bits.Uint[D]](spec SPEC, x D) D {
	sign, mag := signMag(spec, x)
	zero, inf, nan := classify(spec, mag)

	switch {
	case nan:
		return x
	case zero:
		return bits.To[D](1).Or(spec.signMask()) // ±0 → negative smallest non-zero float.
	case !sign:
		return x.Dec(1) // within: +∞ → positive max float
	case inf:
		return x // -∞ → -∞
	default:
		return x.Inc(1) // within: negative max float → -∞
	}
}

func fadd[RND RoundingMode, SPEC spec[D], D bits.Uint[D]](spec SPEC, x, y D) D {
	sx, magx := signMag(spec, x)
	sy, magy := signMag(spec, y)

	_, xInf, xNaN := classify(spec, magx)
	_, yInf, yNaN := classify(spec, magy)

	switch {
	case xNaN:
		return x
	case yNaN:
		return y

	case xInf && yInf:
		if sx != sy {
			// EXCEPTION: illegal operation: adding ±∞ + ∓∞
			return spec.qnan()
		}

		fallthrough
	case xInf:
		return x
	case yInf:
		return y
	}

	f := primFromMag[RND](spec, sx, magx)
	g := primFromMag[RND](spec, sy, magy)

	return f.add(spec, &g).encode(spec)
}

func fsub[RND RoundingMode, SPEC spec[D], D bits.Uint[D]](spec SPEC, x, y D) D {
	return fadd[RND](spec, x, fneg(spec, y))
}

func fdim[RND RoundingMode, SPEC spec[D], D bits.Uint[D]](spec SPEC, x, y D) D {
	r := fsub[RND](spec, x, y)

	if !spec.sign(r) {
		// All non-negative results can be returned as is.
		return r
	}

	if spec.mag(r).Gt(spec.expMask()) {
		// A “negative” NaN should be returned as is.
		return r
	}

	// All negative non-NaN values should return zero.
	var zero D
	return zero
}

func fmul[RND RoundingMode, SPEC spec[D], D bits.Uint[D]](spec SPEC, x, y D) D {
	sx, magx := signMag(spec, x)
	sy, magy := signMag(spec, y)

	_, xInf, xNaN := classify(spec, magx)
	_, yInf, yNaN := classify(spec, magy)

	switch {
	case xNaN:
		return x
	case yNaN:
		return y

	case xInf:
		if magy.IsZero() {
			// EXCEPTION: illegal operation: multiplying: |∞| × |0|
			return spec.qnan()
		}

		return spec.inf(sx != sy)

	case yInf:
		if magx.IsZero() {
			// EXCEPTION: illegal operation: multiplying: |0| × |∞|
			return spec.qnan()
		}

		return spec.inf(sx != sy)
	}

	f := primFromMag[RND](spec, sx, magx)
	g := primFromMag[RND](spec, sy, magy)

	return f.mul(spec, &g).encode(spec)
}

// fmadd returns x * y + z, without rounding between the multiply and the add.
func fmadd[RND RoundingMode, SPEC spec[D], D bits.Uint[D]](spec SPEC, x, y, z D) D {
	sx, magx := signMag(spec, x)
	sy, magy := signMag(spec, y)
	sz, magz := signMag(spec, z)

	_, xInf, xNaN := classify(spec, magx)
	_, yInf, yNaN := classify(spec, magy)
	_, zInf, zNaN := classify(spec, magz)

	switch {
	case xNaN:
		return x
	case yNaN:
		return y
	case zNaN:
		return z

	case xInf:
		if magy.IsZero() {
			// EXCEPTION: illegal operation: multiplying: |∞| × |0|
			return spec.qnan()
		}

		newSign := sx != sy // sign of product x*y

		if newSign != sz {
			// EXCEPTION: illegal operation: adding: ±∞ + ∓∞
			return spec.qnan()
		}

		return spec.inf(newSign)

	case yInf:
		if magx.IsZero() {
			// EXCEPTION: illegal operation: multiplying: |0| × |∞|
			return spec.qnan()
		}

		newSign := sx != sy // sign of product x*y

		if newSign != sz {
			// EXCEPTION: illegal operation: adding: ±∞ + ∓∞
			return spec.qnan()
		}

		return spec.inf(newSign)
	}

	f := primxFromMag[RND](spec, sx, magx)
	g := primxFromMag[RND](spec, sy, magy)

	r := f.mul(spec, &g)

	switch {
	case r.exp >= spec.expMax():
		// arithmetic overflow to ±∞

		if !zInf {
			// EXCEPTION: overflow
			return spec.inf(sx)
		}

		// recheck for sign mismatch infinite addition
		if sx != sz {
			// EXCEPTION: illegal operation: adding: ±∞ + ∓∞
			return spec.qnan()
		}

		fallthrough
	case zInf:
		return z
	}

	h := primxFromMag[RND](spec, sz, magz)

	return r.add(spec, &h).encode(spec)
}

// fmsub returns x * y - z, without rounding between the multiply and the sub.
func fmsub[RND RoundingMode, SPEC spec[D], D bits.Uint[D]](spec SPEC, x, y, z D) D {
	return fmadd[RND](spec, x, y, fneg(spec, z))
}

// fmnsub returns -(x * y) + z, without rounding between the multiply and the add.
func fmnsub[RND RoundingMode, SPEC spec[D], D bits.Uint[D]](spec SPEC, x, y, z D) D {
	return fmadd[RND](spec, fneg(spec, x), y, z)
}

func frcp[RND RoundingMode, SPEC spec[D], D bits.Uint[D]](spec SPEC, x D) D {
	return fdiv[RND](spec, spec.one(), x)
}

func fdiv[RND RoundingMode, SPEC spec[D], D bits.Uint[D]](spec SPEC, x, y D) D {
	sx, magx := signMag(spec, x)
	sy, magy := signMag(spec, y)

	xZero, xInf, xNaN := classify(spec, magx)
	yZero, yInf, yNaN := classify(spec, magy)

	switch {
	case xNaN:
		return x
	case yNaN:
		return y

	case xInf:
		if yInf {
			// EXCEPTION: illegal operation: dividing: |∞| ÷ |∞|
			return spec.qnan()
		}

		return spec.inf(sx != sy)

	case yInf:
		if sx != sy {
			return spec.signMask()
		}

		var zero D
		return zero

	case yZero:
		if xZero {
			// EXCEPTION: illegal operation: dividing |0| ÷ |0|
			return spec.qnan()
		}

		// EXCEPTION: divide by zero
		return spec.inf(sx != sy)
	}

	f := primFromMag[RND](spec, sx, magx)
	g := primFromMag[RND](spec, sy, magy)

	return f.div(spec, &g).encode(spec)
}

func ftrunc[SPEC spec[D], D bits.Uint[D]](spec SPEC, x D) D {
	sx, mag := signMag(spec, x)

	if mag.Gte(spec.expMask()) {
		// NaN and Inf return themselves.
		return x
	}

	exp := max(spec.exp(x).Int(), 1) - spec.expBias()
	if exp < 0 {
		// abs(x) < 1 all round down to ±0
		if sx {
			return spec.signMask()
		}

		var zero D
		return zero
	}

	shift := spec.mantWidth()
	if exp >= shift {
		// This exponent is large enough to not have any fractional part.
		return x
	}

	// Drop the lowest mantissa-e bits, the fractional part, leaving only the integer part.
	return x.AndNot(bits.Pow2m1[D](shift - exp))
}

func fceil[SPEC spec[D], D bits.Uint[D]](spec SPEC, x D) D {
	_, mag := signMag(spec, x)

	zero, inf, nan := classify(spec, mag)
	if zero || inf || nan {
		return x
	}

	return x
}

// fcmp returns in diff the cmp.Compare comparison semantics,
// and returns ok if and only if neither argument was NaN.
func fcmp[SPEC spec[D], D bits.Uint[D]](spec SPEC, x, y D) (diff int, ok bool) {
	magx := spec.mag(x)
	magy := spec.mag(y)

	_, _, xNaN := classify(spec, magx)
	_, _, yNaN := classify(spec, magy)

	if xNaN {
		if yNaN {
			return -1, false
		}

		return 0, false
	}
	if yNaN {
		return 0, false
	}

	if magx.IsZero() && magy.IsZero() {
		return 0, true
	}

	xSign := spec.sign(x)
	ySign := spec.sign(y)

	if xSign {
		if !ySign {
			// All negative values are less than all non-negative values.
			return -1, true
		}

		// When comparing two negative values, the comparison of magnitudes is inverted.
		return -magx.Cmp(magy), true
	}

	if ySign {
		// All non-negative values are greater than all negative values.
		return +1, true
	}

	return magx.Cmp(magy), true
}

// cmpCompare implements cmp.Compare semantics.
func cmpCompare[SPEC spec[D], D bits.Uint[D]](spec SPEC, x, y D) int {
	diff, _ := fcmp(spec, x, y)
	return diff
}

func cmpEqual[SPEC spec[D], D bits.Uint[D]](spec SPEC, x, y D) bool {
	return cmpCompare(spec, x, y) == 0
}

func cmpLess[SPEC spec[D], D bits.Uint[D]](spec SPEC, x, y D) bool {
	return cmpCompare(spec, x, y) < 0
}
