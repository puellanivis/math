package floats

import (
	"cmp"

	"github.com/puellanivis/math/bits/v2"
)

type primx[RND RoundingMode, SPEC spec[D], D bits.Uint[D]] struct {
	sign bool
	exp  int
	mant D
	lo   D
}

func primxFromMag[RND RoundingMode, SPEC spec[D], D bits.Uint[D]](spec SPEC, sign bool, mag D) primx[RND, SPEC, D] {
	exp, mant := normExpMant(spec, mag)

	return primx[RND, SPEC, D]{
		sign: sign,
		exp:  exp,
		mant: mant,
	}
}

func (x *primx[RND, SPEC, D]) cmp(y *primx[RND, SPEC, D]) int {
	if d := cmp.Compare(x.exp, y.exp); d != 0 {
		return d
	}

	if d := x.mant.Cmp(y.mant); d != 0 {
		return d
	}

	return x.lo.Cmp(y.lo)
}

func (x *primx[RND, SPEC, D]) shr(spec SPEC, k int) {
	x.lo = rndShr(x.lo, k).Or(x.mant.Shl(spec.width() - k))
	x.mant = x.mant.Shr(k)
}

func (x *primx[RND, SPEC, D]) renorm(spec SPEC) {
	if x.lo.IsZero() {
		// No extra-precision renorm necessary.
		return
	}

	x.exp, x.mant = renormXPrec(spec, x.exp, x.mant, x.lo)
}

func (x *primx[RND, SPEC, D]) add(spec SPEC, y *primx[RND, SPEC, D]) *primx[RND, SPEC, D] {
	if x.cmp(y) < 0 {
		x, y = y, x
	}

	y.shr(spec, x.exp-y.exp)

	if x.sign != y.sign {
		var borrow D
		x.lo, borrow = bits.Sub(x.lo, y.lo, borrow)
		x.mant, _ = bits.Sub(x.mant, y.mant, borrow)

		x.renorm(spec)

		if x.mant.IsZero() {
			// Subtraction should not return negative zero.
			x.sign = false
		}

		return x
	}

	var carry D
	x.lo, carry = bits.Add(x.lo, y.lo, carry)
	x.mant, carry = bits.Add(x.mant, y.mant, carry)

	if carry.IsZero() {
		return x
	}

	x.exp++
	x.shr(spec, 1)
	x.mant = x.mant.Or(spec.implicitBit())
	return x
}

func (x *primx[RND, SPEC, D]) mul(spec SPEC, y *primx[RND, SPEC, D]) *primx[RND, SPEC, D] {
	x.sign = x.sign != y.sign
	x.exp += y.exp - spec.expBias() + 1
	x.mant, x.lo = bits.Mul(x.mant, y.mant)

	if !x.mant.Test(spec.implicitBit()) {
		x.mant = x.mant.Shl(1).Or(x.lo.Shr(spec.width() - 1))
		x.lo = x.lo.Shl(1)
		x.exp--
	}

	return x
}

func (x *primx[RND, SPEC, D]) div(spec SPEC, y *primx[RND, SPEC, D]) *primx[RND, SPEC, D] {
	x.sign = x.sign != y.sign
	x.exp -= y.exp - spec.expBias() + 1

	for x.mant.Gte(y.mant) {
		x.exp++
		x.shr(spec, 1)
	}

	var rem, zero D
	x.mant, rem = bits.Div(x.mant, x.lo, y.mant)
	x.lo, rem = bits.Div(rem, zero, y.mant)

	if !rem.IsZero() {
		x.lo = x.lo.Or(bits.To[D](1))
	}

	return x
}

func (x primx[RND, SPEC, D]) encode(spec SPEC) D {
	if !x.lo.IsZero() {
		x.mant = x.mant.Or(bits.To[D](1))
	}

	var rnd RND
	return rndEncode(rnd, spec, x.sign, x.exp, x.mant)
}
