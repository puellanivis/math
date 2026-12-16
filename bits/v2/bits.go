package bits

import (
	"math/bits"
)

// UintSize is an alias of the standard library [bits.UintSize].
const UintSize = bits.UintSize

type integerType interface{
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64
}

// To converts a value from a built-in integer type to the specified [Uint] type.
func To[TO Uint[TO], FROM integerType](from FROM) TO {
	var z TO
	return z.from(0, uint64(from))
}

// Cast converts the src Uint to another Uint type,
// smaller uints are zero-extended to larger uints,
// and larger uints are truncated to smaller uints.
func Cast[TO Uint[TO], FROM Uint[FROM]](src FROM) TO {
	var dst TO
	return dst.from(src.to())
}

// Add returns the sum with carry of x, y, and carry: sum = x + y + carry.
// The carry input must be 0 or 1; otherwise the behavior is undefined.
// The carryOut output is guaranteed to be 0 or 1.
//
// This function's execution time does not depend on the inputs.
func Add[U Uint[U]](x, y, carry U) (sum, carryOut U) {
	return x.adc(y, carry)
}

// Sub returns the difference of x, y, and borrow: diff = x - y - borrow.
// The borrow input must be 0 or 1; otherwise the behavior is undefined.
// The borrowOut output is guaranteed to be 0 or 1.
//
// This function's execution time does not depend on the inputs.
func Sub[U Uint[U]](x, y, borrow U) (diff, borrowOut U) {
	return x.sbb(y, borrow)
}

// Mul returns the full-width product of x and y: (hi, lo) = x * y
// with the product bits' upper half returned in hi and the lower half returned in lo.
//
// This function's execution time does not depend on the inputs.
func Mul[U Uint[U]](x, y U) (hi, lo U) {
	return x.mul(y)
}

// Div returns the quotient and remainder of (hi, lo) divided by y: quo = (hi, lo)/y, rem = (hi, lo)%y
// with the dividend bits' upper half in parameter hi and the lower half in parameter lo.
// Div panics for y == 0 (division by zero) or y <= hi (quotient overflow).
func Div[U Uint[U]](hi, lo, y U) (quo, rem U) {
	return lo.div(hi, y)
}

// Rem returns the remainder of (hi, lo) divided by y: (hi, lo)%y
// with the dividend bits' upper half in parameter hi and the lower half in parameter lo.
// Rem panics for y == 0 (division by zero) but, unlike Div, it doesn't panic on a quotient overflow.
func Rem[U Uint[U]](hi, lo, y U) U {
	return lo.rem(hi, y)
}

// RotateLeft returns the value of x rotated left by (k mod UintSize) bits.
// To rotate x right by k bits, call RotateLeft(x, -k).
//
// This function's execution time does not depend on the inputs.
func RotateLeft[U Uint[U], I integerType](x U, k I) U {
	return x.rotl(int(k))
}

// MmaskInsert copies the bits from y into x according to the bits set in mask,
// that is: (y & mask) | (x &^ mask).
func MaskInsert[U Uint[U]](x, y, mask U) U {
	return x.maskInsert(y, mask)
}

// Shl returns the value of x shifted left by k bits,
// shifting zeros into the lower bits.
func Shl[U Uint[U], I integerType](x U, k I) U {
	return x.Shl(int(k))
}

// Shr returns the value of x shifted right by k bits,
// shifting zeros into the upper bits.
func Shr[U Uint[U], I integerType](x U, k I) U {
	return x.Shr(int(k))
}

// Sra returns the value of x shifted right by k bits,
// shifting the most significant bit into the upper bits.
func Sra[U Uint[U], I integerType](x U, k I) U {
	return x.Sra(int(k))
}

// Pow2 returns the integer power of 2 to the power of k.
func Pow2[U Uint[U], I integerType](k I) U {
	return To[U](k).pow2()
}

// Pow2m1 returns the integer power of 2 to the power of k minus 1.
func Pow2m1[U Uint[U], I integerType](k I) U {
	return Pow2[U](k).Dec(1)
}

// Len returns the minimum number of bits required to represent the Uint;
// the result is 0 for x == 0
func Len[U Uint[U]](x U) int {
	return x.len()
}

// LeadingZeros returns the number of leading zero bits in x;
// the result is the bit size for x == 0.
func LeadingZeros[U Uint[U]](x U) int {
	return x.lzcnt()
}

// OnesCount returns the number of one bits ("population count") in x.
func OnesCount[U Uint[U]](x U) int {
	return x.popcnt()
}

// Reverse returns the value of x with its bits in reversed order.
func Reverse[U Uint[U]](x U) U {
	return x.rbit()
}

// ReverseBytes returns the value of x with its bytes in reversed order.
func ReverseBytes[U Uint[U]](x U) U {
	return x.bswap()
}

// TrailingZeros returns the number of trailing bits in x;
// the result is the bit size for x == 0.
func TrailingZeros[U Uint[U]](x U) int {
	return x.tzcnt()
}

// Max returns the largest value of a fixed number of arguments of Uint types.
// There must be at least one argument.
func Max[U Uint[U]](x U, y ...U) U {
	for _, v := range y {
		x = x.max(v)
	}
	return x
}

// Min returns the smallest value of a fixed number of arguments of Uint types.
// There must be at least one argument.
func Min[U Uint[U]](x U, y ...U) U {
	for _, v := range y {
		x = x.min(v)
	}
	return x
}

// Uint defines a generic unsigned integer interface.
type Uint[U Uint[U]] interface {
	Int() int    // Returns the number modulo bits.UintSize cast into an int.
	Uint() uint  // Returns the number modulo bits.UintSize cast into a uint.

	// from is not exposed because it does not operate on the receiver.
	from(hi, lo uint64) U
	// to is not exposed because I don't want to expose an alternate cast.
	to() (hi, lo uint64)

	// adc is not exposed because it is a non-binary operation with more than one result.
	adc(y, carryIn U) (sum, carryOut U)
	// sbb is not exposed because it is a non-binary operation with more than one result.
	sbb(y, borrowIn U) (diff, borrowOut U)
	// mul is not exposed because although a binary operation, it returns more than one result.
	mul(y U) (hi, lo U)
	// div is not exposed because it passes more than two operands out of order, and returns more than one result.
	div(hi, y U) (quo, rem U)
	// rem is not exposed because it passes more than two operands out of order.
	rem(hi, y U) U

	maskInsert(y, mask U) U // (x &^ mask) | (y & mask)
	bswap() U // bswap returns the number with its bytes in reversed order.
	rbit() U  // rbit returns the number with its bits in reversed order.

	len() int // len returns the position of the most significant set bit; the result is 0 for x == 0.
	lzcnt() int  // lzcnt returns the number of leading zero bits in x; the result is the bit size for x == 0.
	popcnt() int // popcnt returns the number of one bits ("population count") in x.
	tzcnt() int  // tzcnt returns the number of trailing zero bits in x; the result is bit size for x == 0.

	rotl(k int) U // rotl returns the number rotated left by (k modulo bit size) bits.
	pow2() U      // pow2 returns the integer power of 2 raised by the number.

	max(y U) U // max returns the largest of the two numbers.
	min(y U) U // min returns the smallest of the two numbers.

	AppendText(b []byte) ([]byte, error)
	Append(buf []byte, base int) ([]byte, error)

	Add(y U) U // Add returns the sum modulo bit size of y added to the number.
	Sub(y U) U // Sub returns the difference modulo bit size of y subtracted from the number.
	Neg() U    // Neg returns the two's complement of the number.

	Inc(delta int) U // Inc returns the sum modulo bit size of a simple integer added to the number.
	Dec(delta int) U // Dec returns the difference modulo bit size of a simple integer subtracted from the number.

	Mul(y U) U // Mul returns the lower half of the double-width product of the number multiplied by y.
	Div(y U) U // Div returns the quotient of the number divided by y.
	Mod(y U) U // Mod returns the number modulo y.

	And(y U) U    // And returns the bit-wise AND of the number and y.
	Or(y U) U     // Or returns the bit-wise OR of the number and y.
	Xor(y U) U    // Xor returns the bit-wise exclusive or (XOR) of the number and y.
	AndNot(y U) U // AndNot returns the number bit-wise AND'ed with the one's complement of y.
	Not() U       // Not returns the one's complement of the number.

	Shl(k int) U  // Shl returns the number of x shifted left by k bits, shifting zeros into the lower bits.
	Shr(k int) U  // Shr returns the number of x shifted right by k bits, shifting zeros into the upper bits.
	Sra(k int) U  // Shr returns the number of x shifted right by k bits, shifting the MSB into the upper bits.

	// Cmp returns:
	//   -1: the number is less than y.
	//    0: the number is equal to y.
	//    1: the number is greater than y.
	Cmp(y U) int
	Test(y U) bool // Test returns true if any of the bits set in y are also set in the number.

	Eq(y U) bool  // Eq returns true if the number is equal to y.
	Neq(y U) bool // Neq returns true if the number is not equal to y.
	Lt(y U) bool  // Lt returns true if the number is less than y.
	Lte(y U) bool // Lte returns true if the number is less than, or equal to y.
	Gt(y U) bool  // Gt returns true if the number is greater than y.
	Gte(y U) bool // Gte returns true if the number is greater than, or equal to y.

	// Golang compatible aliases.
	IsZero() bool     // x.Eq(0)
	Compare(y U) int  // x.Cmp(y)
	Equal(y U) bool   // x.Eq(y)
	Less(y U) bool    // x.Lt(y)
}
