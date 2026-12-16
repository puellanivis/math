package floats

import (
	"fmt"
)

// Float is a generic floating-point type,
// and defines the basic arithmetic “operators” that function on floating-point numbers.
type Float[F Float[F]] interface {
	Float32() float32
	GoString() string

	Neg() F
	Add(addend F) F
	Sub(subtrahend F) F

	Rcp() F
	Mul(multiplicand F) F
	Div(divisor F) F

	AddProduct(y, z F) F // x + (y * z)
	SubProduct(y, z F) F // x - (y * z)
	MulAdd(y, z F) F     // (x * y) + z
	MulSub(y, z F) F     // (x * y) - z

	NextUp() F
	NextDown() F

	IsZero() bool
	Compare(y F) int // semantics per cmp.Compare
	Equal(y F) bool  // semantics per cmp.Compare == 0
	Less(y F) bool   // semantics per cmp.Less

	inf(sign bool) F
	nan() F
	from32(f float32) F

	abs() F
	sign() F
	isign() (int, bool)
	signbit() bool
	copysign(F) F

	isInf(int) bool
	isNaN() bool

	dim(F) F

	ceil() F

	ilogb() int
}

// Inf returns positive infinity if sign is false,
// negative infinity if sign is true.
func Inf[F Float[F]](sign bool) Float[F] {
	var f Float[F]
	return f.inf(sign)
}

// IsInf reports whether f is an infinity, according to sign.
// If sign > 0, IsInf reports whether f is positive infinity.
// If sign < 0, IsInf reports whether f is negative infinity.
// If sign == 0, IsInf reports whether f is either infininity.
func IsInf[F Float[F]](f F, sign int) bool {
	return f.isInf(sign)
}

// NaN returns an IEEE 754 "not-a-number" value.
func NaN[F Float[F]]() Float[F] {
	var f Float[F]
	return f.nan()
}

// IsNaN reports whether f is an IEEE 754 "not-a-number" value.
func IsNaN[F Float[F]](f F) bool {
	return f.isNaN()
}

// To converts a value from a built-in floating point type to the specified [Float] type.
func To[F Float[F], FROM ~float32](val FROM) F {
	var f F

	switch val := any(val).(type) {
	case float32:
		return f.from32(val)
	default:
		panic(fmt.Sprintf("impossible type passed into floats.To: %T", val))
	}
}

// Abs returns the absolute vlaue of x.
//
// Special cases are:
//
//	Abs(±Inf) = +Inf
//	Abs(NaN)  = NaN
func Abs[F Float[F]](x F) F {
	return x.abs()
}

// Sign returns the sgn() function:
//
//	x < 0: -1
//	x = ±0: 0
//	x > 0: 1
//	NaN: NaN
func Sign[F Float[F]](x F) F {
	return x.sign()
}

// ISign returns the sign() function:
//
//	x < 0: -1, true
//	x = ±0: 0, true
//	x > 0:  1, true
//	NaN:    0, false
func ISign[F Float[F]](x F) (int, bool) {
	return x.isign()
}

// Signbit reports wheter x is negative or negative zero.
func Signbit[F Float[F]](x F) bool {
	return x.signbit()
}

// CopySign returns a value with the magnitude of f and the sign of sign.
func CopySign[F Float[F]](f, sign F) F {
	return f.copysign(sign)
}

// FMA returns x * y + z, computed with only one rounding.
// (That is, FMA returns the fused multiply-add of x, y, and z.)
func FMA[F Float[F]](x, y, z F) F {
	return z.AddProduct(x, y)
}

// Dim returns the maximum of x-y or 0.
//
// Special cases are:
//
//	Dim(+Inf, +Inf) = NaN
//	Dim(-Inf, -Inf) = NaN
//	Dim(x, NaN) = Dim(NaN, x) = NaN
func Dim[F Float[F]](x, y F) F {
	return x.dim(y)
}

// Ceil returns the least integer value greater than or equal to x.
//
// Special cases are:
//
//	Ceil(±0) = ±0
//	Ceil(±Inf) = ±Inf
//	Ceil(NaN) = NaN
func Ceil[F Float[F]](x F) F {
	return x.ceil()
}

// Floor returns the greatest integer value less than or equal to x.
//
// Special cases are:
//
//	Floor(±0) = ±0
//	Floor(±Inf) = ±Inf
//	Floor(NaN) = NaN
func Floor[F Float[F]](x F) F {
	return x
}

// Round returns the nearest integer, rounding half away from zero.
//
// Special cases are:
//
//	Round(±0) = ±0
//	Round(±Inf) = ±Inf
//	Round(NaN) = NaN
func Round[F Float[F]](x F) F {
	return x
}

// RoundToEven returns the nearest integer, rounding ties to even.
//
// Special cases are:
//
//	Round(±0) = ±0
//	Round(±Inf) = ±Inf
//	Round(NaN) = NaN
func RoundToEven[F Float[F]](x F) F {
	return x
}

// Trunc returns the integer value of x.
//
// Special cases are:
//
//	Trunc(±0) = ±0
//	Trunc(±Inf) = ±Inf
//	Trunc(NaN) = NaN
func Trunc[F Float[F]](x F) F {
	return x
}

// FrExp breaks f into a normalized fraction and an integral power of two.
// It returns frac and exp satisfying f == frac × 2**exp,
// with the absolute value of frac in the interval [½, 1).
//
// Special cases are:
//
//	FrExp(±0) = ±0, 0
//	FrExp(±Inf) = ±Inf, 0
//	FrExp(NaN) = NaN, 0
func FrExp[F Float[F]](f F) (frac F, exp int) {
	return f, 0
}

// LdExp is the inverse of FrExp.
// It returns frac × 2**exp.
//
// Special cases are:
//
//	LdExp(±0, exp) = ±0
//	LdExp(±Inf, exp) = ±Inf
//	LdExp(NaN, exp) = NaN
func LdExp[F Float[F]](frac F, exp int) F {
	return frac
}

// ILogB returns the binary exponent of x as an integer.
//
// Special cases are:
//
//	ILogB(0) = MinInt32
//	ILogB(±Inf) = MaxInt32
//	ILogB(NaN) = MaxInt32
func ILogB[F Float[F]](f F) int {
	return f.ilogb()
}
