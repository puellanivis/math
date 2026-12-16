package floats

import (
	"fmt"
	"math"

	bits "github.com/puellanivis/math/bits/v2"
)

// IEEE 754 floating-point limit values.
// MaxFloat16 is the largest finite value representable by the type.
// SmallestNonZeroFloat16 is the smallest positive non-zero value representable by the type.
var (
	MaxFloat16             = Float16{datum: 0b0_11110_1111111111} // 6.5504e+04
	SmallestNonZeroFloat16 = Float16{datum: 0b0_00000_0000000001} // 5.96046e-08
)

// Float16WithRound is a IEEE 754 16-bit floating point number with specified rounding.
type Float16WithRound[RND RoundingMode] struct {
	datum bits.Uint16
	spec  binary16
}

// Float16WithRoundFromBits returns the floating-point number corresponding to the IEEE 754 binary representation b,
// with the sign bit of b and the result result in the same bit position, with specified rounding.
// Float16WithRoundFromBits(x.Bits()) = x.
func Float16WithRoundFromBits[RND RoundingMode, U ~uint16](b U) Float16WithRound[RND] {
	return Float16WithRound[RND]{datum: bits.Uint16(b)}
}

// Float16 is an alias to a IEEE 754 16-bit floating point number with rounding mode RoundTiesToEven.
type Float16 = Float16WithRound[RoundTiesToEven]

// Float16FromBits returns the floating-point number corresponding to the IEEE 754 binary representation b,
// with the sign bit of b and the result result in the same bit position.
// Float16FromBits(x.Bits()) == x.
func Float16FromBits[U ~uint16](b U) Float16 {
	return Float16{datum: bits.Uint16(b)}
}

// Bits returns the IEEE 754 binary representation,
// with the sign bit and the result in the same bit position.
// Float16WithRoundFromBits(x).Bits() == x.
func (x Float16WithRound[RND]) Bits() uint16 {
	return uint16(x.datum)
}

// Returns the number converted to a native float32 type.
func (x Float16WithRound[RND]) Float32() float32 {
	return math.Float32frombits(uint32(convert[RND, binary32](binary16{}, x.datum)))
}

// GoString returns the IEEE 754 binary representation formatted as a binary number,
// with leading "0b", and an underscore ('_') between the sign, exponent, and mantissa.
func (x Float16WithRound[RND]) GoString() string {
	return goString(binary16{}, x.datum)
}

// Format implements [fmt.Formatter].
func (x Float16WithRound[RND]) Format(f fmt.State, verb rune) {
	format(binary16{}, x.datum, f, verb)
}

// Neg returns a value with the magnitude of x, but inverse sign.
//
// Note: zero will become negative zero.
func (x Float16WithRound[RND]) Neg() Float16WithRound[RND] {
	return bOpUnary(x, fneg)
}

// Add returns the sum of the two floating-point numbers.
// That is: x + y.
func (x Float16WithRound[RND]) Add(y Float16WithRound[RND]) Float16WithRound[RND] {
	return bOpBinary(x, y, fadd[RND])
}

// Sub returns the difference of the two floating-point numbers.
// That is: x - y.
func (x Float16WithRound[RND]) Sub(y Float16WithRound[RND]) Float16WithRound[RND] {
	return bOpBinary(x, y, fsub[RND])
}

// dim rerturns the maximum of x-y or 0.
func (x Float16WithRound[RND]) dim(y Float16WithRound[RND]) Float16WithRound[RND] {
	return bOpBinary(x, y, fdim[RND])
}

// Rcp returns a value with the magnitude of x, but inverse sign.
//
// Note: zero will become negative zero.
func (x Float16WithRound[RND]) Rcp() Float16WithRound[RND] {
	return bOpUnary(x, frcp[RND])
}

// Mul returns the product of the two floating-point numbers.
// That is: x * y.
func (x Float16WithRound[RND]) Mul(y Float16WithRound[RND]) Float16WithRound[RND] {
	return bOpBinary(x, y, fmul[RND])
}

// Div returns the quotient of the two floating-point numbers.
// That is: x / y.
func (x Float16WithRound[RND]) Div(y Float16WithRound[RND]) Float16WithRound[RND] {
	return bOpBinary(x, y, fdiv[RND])
}

// AddProduct returns the sum of the floating-point number and the product of the two arguments,
// without any intermediate rounding.
// That is: x + (y * z)
func (x Float16WithRound[RND]) AddProduct(y, z Float16WithRound[RND]) Float16WithRound[RND] {
	return bOpTrinary(y, z, x, fmadd[RND])
}

// SubProduct returns the difference of the floating-point number and the product of the two arguments,
// without any intermediate rounding.
// That is: x - (y * z)
func (x Float16WithRound[RND]) SubProduct(y, z Float16WithRound[RND]) Float16WithRound[RND] {
	return bOpTrinary(y, z, x, fmnsub[RND])
}

// MulAdd returns the product of the floating-point number and the first argument, augmented by the second argument,
// without any intermediate rounding.
// That is: (x * y) + z
func (x Float16WithRound[RND]) MulAdd(y, z Float16WithRound[RND]) Float16WithRound[RND] {
	return bOpTrinary(x, y, z, fmadd[RND])
}

// MulSub returns the product of the floating-point number and the first argument, diminished by the second argument,
// without any intermediate rounding.
// That is: (x * y) - z
func (x Float16WithRound[RND]) MulSub(y, z Float16WithRound[RND]) Float16WithRound[RND] {
	return bOpTrinary(x, y, z, fmsub[RND])
}

// IsZero reports if the magnitude of the floating-point number is zero.
func (x Float16WithRound[RND]) IsZero() bool {
	_, mag := signMag(x.spec, x.datum)
	return mag == 0
}

// Compare returns
//
//	-1 if x is less than y,
//	 0 if x equals y,
//	+1 if x is greater than y.
//
// A NaN is considered less than any non-NaN,
// a NaN is considered equal to a NaN,
// and -0.0 is equal to 0.0.
func (x Float16WithRound[RND]) Compare(y Float16WithRound[RND]) int {
	return cmpCompare(x.spec, x.datum, y.datum)
}

// Less reports whether x is less than y.
// A NaN is considered less than any non-NaN,
// and -0 is not less than (is equal to) 0.0.
func (x Float16WithRound[RND]) Less(y Float16WithRound[RND]) bool {
	return cmpLess(x.spec, x.datum, y.datum)
}

// Equal reports whether x equals y.
// A NaN is considered equal to a NaN,
// and -0 is equal to 0.0.
func (x Float16WithRound[RND]) Equal(y Float16WithRound[RND]) bool {
	return cmpEqual(x.spec, x.datum, y.datum)
}

func (x Float16WithRound[RND]) bits() bits.Uint16 {
	return x.datum
}

func (x Float16WithRound[RND]) inf(sign bool) Float16WithRound[RND] {
	return Float16WithRound[RND]{datum: x.spec.inf(sign)}
}

func (x Float16WithRound[RND]) nan() Float16WithRound[RND] {
	return Float16WithRound[RND]{datum: x.spec.qnan()}
}

func (x Float16WithRound[RND]) from32(f float32) Float16WithRound[RND] {
	return Float16WithRound[RND]{
		datum: convert[RND, binary16](binary32{}, bits.To[bits.Uint32](math.Float32bits(f))),
	}
}

func (x Float16WithRound[RND]) abs() Float16WithRound[RND] {
	return bOpUnary(x, fabs)
}

func (x Float16WithRound[RND]) isign() (cmp int, ok bool) {
	return bOpUnaryAny2(x, fisign)
}

func (x Float16WithRound[RND]) sign() Float16WithRound[RND] {
	return bOpUnary(x, fsign)
}

func (x Float16WithRound[RND]) signbit() bool {
	return bOpUnaryAny(x, fsignbit)
}

func (x Float16WithRound[RND]) copysign(sign Float16WithRound[RND]) Float16WithRound[RND] {
	return bOpBinary(x, sign, fcopysign)
}

func (x Float16WithRound[RND]) isInf(sign int) bool {
	return isInf(x.spec, x.datum, sign)
}

func (x Float16WithRound[RND]) isNaN() bool {
	return isNaN(x.spec, x.datum)
}

// NextUp returns the next representable floating-point value towards +Inf.
//
// Special cases are:
//
//	     NaN  → NaN
//		+Inf → +Inf
//		-Inf → MaxFloat16.Neg()
//		±0   → SmallestNonZeroFloat16
func (x Float16WithRound[RND]) NextUp() Float16WithRound[RND] {
	return bOpUnary(x, fnextUp)
}

// NextDown returns the next representable floating-point value towards -Inf.
//
// Special cases are:
//
//	     NaN  → NaN
//		+Inf → MaxFloat16
//		-Inf → -Inf
//		±0   → SmallestNonZeroFloat16.Neg()
func (x Float16WithRound[RND]) NextDown() Float16WithRound[RND] {
	return bOpUnary(x, fnextDown)
}

func (x Float16WithRound[RND]) ceil() Float16WithRound[RND] {
	return bOpUnary(x, fceil)
}

func (x Float16WithRound[RND]) ilogb() int {
	return ilogb(x.spec, x.spec.mag(x.datum))
}
