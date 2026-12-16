package floats

import (
	"fmt"
	"math"

	bits "github.com/puellanivis/math/bits/v2"
)

// IEEE 754 floating-point limit values.
// MaxFloat8p4 is the largest finite value representable by the type.
// SmallestNonZeroFloat8p4 is the smallest positive non-zero value representable by the type.
var (
	MaxFloat8p4             = Float8p4{datum: 0b0_11110_111} // 2.4e+2
	SmallestNonZeroFloat8p4 = Float8p4{datum: 0b0_00000_001} // 1.3671875e-2
)

// Float8p4WithRound is a IEEE 754 16-bit floating point number with specified rounding.
type Float8p4WithRound[RND RoundingMode] struct {
	datum bits.Uint8
	spec  binary8p4
}

// Float8p4WithRoundFromBits returns the floating-point number corresponding to the IEEE 754 binary representation b,
// with the sign bit of b and the result result in the same bit position, with specified rounding.
// Float8p4WithRoundFromBits(x.Bits()) = x.
func Float8p4WithRoundFromBits[RND RoundingMode, U ~uint8](b U) Float8p4WithRound[RND] {
	return Float8p4WithRound[RND]{datum: bits.Uint8(b)}
}

// Float8p4 is an alias to a IEEE 754 16-bit floating point number with rounding mode RoundTiesToEven.
type Float8p4 = Float8p4WithRound[RoundTiesToEven]

// Float8p4FromBits returns the floating-point number corresponding to the IEEE 754 binary representation b,
// with the sign bit of b and the result result in the same bit position.
// Float8p4FromBits(x.Bits()) == x.
func Float8p4FromBits[U ~uint8](b U) Float8p4 {
	return Float8p4{datum: bits.Uint8(b)}
}

// Bits returns the IEEE 754 binary representation,
// with the sign bit and the result in the same bit position.
// Float8p4WithRoundFromBits(x).Bits() == x.
func (x Float8p4WithRound[RND]) Bits() uint8 {
	return uint8(x.datum)
}

// Returns the number converted to a native float32 type.
func (x Float8p4WithRound[RND]) Float32() float32 {
	return math.Float32frombits(uint32(convert[RND, binary32](binary8p4{}, x.datum)))
}

// GoString returns the IEEE 754 binary representation formatted as a binary number,
// with leading "0b", and an underscore ('_') between the sign, exponent, and mantissa.
func (x Float8p4WithRound[RND]) GoString() string {
	return goString(binary8p4{}, x.datum)
}

// Format implements [fmt.Formatter].
func (x Float8p4WithRound[RND]) Format(f fmt.State, verb rune) {
	format(binary8p4{}, x.datum, f, verb)
}

// Neg returns a value with the magnitude of x, but inverse sign.
//
// Note: zero will become negative zero.
func (x Float8p4WithRound[RND]) Neg() Float8p4WithRound[RND] {
	return bOpUnary(x, fneg)
}

// Add returns the sum of the two floating-point numbers.
// That is: x + y.
func (x Float8p4WithRound[RND]) Add(y Float8p4WithRound[RND]) Float8p4WithRound[RND] {
	return bOpBinary(x, y, fadd[RND])
}

// Sub returns the difference of the two floating-point numbers.
// That is: x - y.
func (x Float8p4WithRound[RND]) Sub(y Float8p4WithRound[RND]) Float8p4WithRound[RND] {
	return bOpBinary(x, y, fsub[RND])
}

// dim rerturns the maximum of x-y or 0.
func (x Float8p4WithRound[RND]) dim(y Float8p4WithRound[RND]) Float8p4WithRound[RND] {
	return bOpBinary(x, y, fdim[RND])
}

// Rcp returns a value with the magnitude of x, but inverse sign.
//
// Note: zero will become negative zero.
func (x Float8p4WithRound[RND]) Rcp() Float8p4WithRound[RND] {
	return bOpUnary(x, frcp[RND])
}

// Mul returns the product of the two floating-point numbers.
// That is: x * y.
func (x Float8p4WithRound[RND]) Mul(y Float8p4WithRound[RND]) Float8p4WithRound[RND] {
	return bOpBinary(x, y, fmul[RND])
}

// Div returns the quotient of the two floating-point numbers.
// That is: x / y.
func (x Float8p4WithRound[RND]) Div(y Float8p4WithRound[RND]) Float8p4WithRound[RND] {
	return bOpBinary(x, y, fdiv[RND])
}

// AddProduct returns the sum of the floating-point number and the product of the two arguments,
// without any intermediate rounding.
// That is: x + (y * z)
func (x Float8p4WithRound[RND]) AddProduct(y, z Float8p4WithRound[RND]) Float8p4WithRound[RND] {
	return bOpTrinary(y, z, x, fmadd[RND])
}

// SubProduct returns the difference of the floating-point number and the product of the two arguments,
// without any intermediate rounding.
// That is: x - (y * z)
func (x Float8p4WithRound[RND]) SubProduct(y, z Float8p4WithRound[RND]) Float8p4WithRound[RND] {
	return bOpTrinary(y, z, x, fmnsub[RND])
}

// MulAdd returns the product of the floating-point number and the first argument, augmented by the second argument,
// without any intermediate rounding.
// That is: (x * y) + z
func (x Float8p4WithRound[RND]) MulAdd(y, z Float8p4WithRound[RND]) Float8p4WithRound[RND] {
	return bOpTrinary(x, y, z, fmadd[RND])
}

// MulSub returns the product of the floating-point number and the first argument, diminished by the second argument,
// without any intermediate rounding.
// That is: (x * y) - z
func (x Float8p4WithRound[RND]) MulSub(y, z Float8p4WithRound[RND]) Float8p4WithRound[RND] {
	return bOpTrinary(x, y, z, fmsub[RND])
}

// IsZero reports if the magnitude of the floating-point number is zero.
func (x Float8p4WithRound[RND]) IsZero() bool {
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
func (x Float8p4WithRound[RND]) Compare(y Float8p4WithRound[RND]) int {
	return cmpCompare(x.spec, x.datum, y.datum)
}

// Less reports whether x is less than y.
// A NaN is considered less than any non-NaN,
// and -0 is not less than (is equal to) 0.0.
func (x Float8p4WithRound[RND]) Less(y Float8p4WithRound[RND]) bool {
	return cmpLess(x.spec, x.datum, y.datum)
}

// Equal reports whether x equals y.
// A NaN is considered equal to a NaN,
// and -0 is equal to 0.0.
func (x Float8p4WithRound[RND]) Equal(y Float8p4WithRound[RND]) bool {
	return cmpEqual(x.spec, x.datum, y.datum)
}

func (x Float8p4WithRound[RND]) bits() bits.Uint8 {
	return x.datum
}

func (x Float8p4WithRound[RND]) inf(sign bool) Float8p4WithRound[RND] {
	return Float8p4WithRound[RND]{datum: x.spec.inf(sign)}
}

func (x Float8p4WithRound[RND]) nan() Float8p4WithRound[RND] {
	return Float8p4WithRound[RND]{datum: x.spec.qnan()}
}

func (x Float8p4WithRound[RND]) from32(f float32) Float8p4WithRound[RND] {
	return Float8p4WithRound[RND]{
		datum: convert[RND, binary8p4](binary32{}, bits.To[bits.Uint32](math.Float32bits(f))),
	}
}

func (x Float8p4WithRound[RND]) abs() Float8p4WithRound[RND] {
	return bOpUnary(x, fabs)
}

func (x Float8p4WithRound[RND]) isign() (cmp int, ok bool) {
	return bOpUnaryAny2(x, fisign)
}

func (x Float8p4WithRound[RND]) sign() Float8p4WithRound[RND] {
	return bOpUnary(x, fsign)
}

func (x Float8p4WithRound[RND]) signbit() bool {
	return bOpUnaryAny(x, fsignbit)
}

func (x Float8p4WithRound[RND]) copysign(sign Float8p4WithRound[RND]) Float8p4WithRound[RND] {
	return bOpBinary(x, sign, fcopysign)
}

func (x Float8p4WithRound[RND]) isInf(sign int) bool {
	return isInf(x.spec, x.datum, sign)
}

func (x Float8p4WithRound[RND]) isNaN() bool {
	return isNaN(x.spec, x.datum)
}

// NextUp returns the next representable floating-point value towards +Inf.
//
// Special cases are:
//
//	     NaN  → NaN
//		+Inf → +Inf
//		-Inf → MaxFloat8p4.Neg()
//		±0   → SmallestNonZeroFloat8p4
func (x Float8p4WithRound[RND]) NextUp() Float8p4WithRound[RND] {
	return bOpUnary(x, fnextUp)
}

// NextDown returns the next representable floating-point value towards -Inf.
//
// Special cases are:
//
//	     NaN  → NaN
//		+Inf → MaxFloat8p4
//		-Inf → -Inf
//		±0   → SmallestNonZeroFloat8p4.Neg()
func (x Float8p4WithRound[RND]) NextDown() Float8p4WithRound[RND] {
	return bOpUnary(x, fnextDown)
}

func (x Float8p4WithRound[RND]) ceil() Float8p4WithRound[RND] {
	return bOpUnary(x, fceil)
}

func (x Float8p4WithRound[RND]) ilogb() int {
	return ilogb(x.spec, x.spec.mag(x.datum))
}
