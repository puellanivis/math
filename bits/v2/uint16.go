package bits

import (
	"cmp"
	"fmt"
	"math/bits"
	"strconv"
)

type Uint16 uint16

func Uint16From[FROM integerType](from FROM) Uint16 {
	return Uint16(from)
}

func (x Uint16) Int() int {
	return int(x)
}

func (x Uint16) Uint() uint {
	return uint(x)
}

func (x Uint16) from(hi, lo uint64) Uint16 {
	return Uint16(lo)
}

func (x Uint16) to() (hi, lo uint64) {
	return 0, uint64(x)
}

func (x Uint16) AppendText(b []byte) ([]byte, error) {
	return x.Append(b, 10)
}

func (x Uint16) Append(buf []byte, base int) ([]byte, error) {
	if base < 2 || base > len(digits) {
		return buf, fmt.Errorf("bits.Uint: illegal format base: %d", base)
	}

	return strconv.AppendUint(buf, uint64(x), base), nil
}

func (x Uint16) adc(y, carry Uint16) (sum, carryOut Uint16) {
	tmp := uint(x) + uint(y) + uint(carry)
	sum = Uint16(tmp)
	carryOut = Uint16(tmp >> 16)
	return
}

func (x Uint16) sbb(y, borrow Uint16) (diff, borrowOut Uint16) {
	diff = x - y - borrow
	// The difference will underflow if the top bit of x is not set and thee top bit of y is set (^x & y)
	// or if they are the same (^(x ^ y)) and a borrow from the lower place happens.
	// If that borrow happens, the result will be 1 - 1 - 1 = 0 - 0 - 1 = 1 (& diff).
	borrowOut = ((^x & y) | (^(x ^ y) & diff)) >> 15
	return
}

func (x Uint16) mul(y Uint16) (hi, lo Uint16) {
	tmp := uint(x) * uint(y)
	hi, lo = Uint16(tmp >> 16), Uint16(tmp)
	return
}

func (x Uint16) div(hi, y Uint16) (quo, rem Uint16) {
	if y != 0 && y <= hi {
		panic(overflowError)
	}
	z := uint(hi)<<16 | uint(x)
	quo, rem = Uint16(z/uint(y)), Uint16(z%uint(y))
	return
}

func (x Uint16) rem(hi, y Uint16) Uint16 {
	z := uint(hi)<<16 | uint(x)
	return Uint16(z % uint(y))
}

func (x Uint16) Add(y Uint16) Uint16 {
	return x+y
}

func (x Uint16) Sub(y Uint16) Uint16 {
	return x-y
}

func (x Uint16) Neg() Uint16 {
	return -x
}

func (x Uint16) Inc(delta int) Uint16 {
	return x+Uint16(delta)
}

func (x Uint16) Dec(delta int) Uint16 {
	return x-Uint16(delta)
}

func (x Uint16) Mul(y Uint16) Uint16 {
	return x*y
}

func (x Uint16) Div(y Uint16) Uint16 {
	return x/y
}

func (x Uint16) Mod(y Uint16) Uint16 {
	return x%y
}

func (x Uint16) And(y Uint16) Uint16 {
	return x & y
}

func (x Uint16) Or(y Uint16) Uint16 {
	return x | y
}

func (x Uint16) Xor(y Uint16) Uint16 {
	return x ^ y
}

func (x Uint16) AndNot(y Uint16) Uint16 {
	return x &^ y
}

func (x Uint16) Not() Uint16 {
	return ^x
}

func (x Uint16) maskInsert(y, mask Uint16) Uint16 {
	return (y & mask) | (x &^ mask)
}

func (x Uint16) rotl(k int) Uint16 {
	return Uint16(bits.RotateLeft16(uint16(x), k))
}

func (x Uint16) Shl(k int) Uint16 {
	return x << k
}

func (x Uint16) pow2() Uint16 {
	return 1 << x
}

func (x Uint16) Shr(k int) Uint16 {
	return x >> k
}

func (x Uint16) Sra(k int) Uint16 {
	return Uint16(int16(x) >> k)
}

func (x Uint16) len() int {
	return bits.Len16(uint16(x))
}

func (x Uint16) bswap() Uint16 {
	return Uint16(bits.ReverseBytes16(uint16(x)))
}

func (x Uint16) rbit() Uint16 {
	return Uint16(bits.Reverse16(uint16(x)))
}

func (x Uint16) lzcnt() int {
	return bits.LeadingZeros16(uint16(x))
}

func (x Uint16) popcnt() int {
	return bits.OnesCount16(uint16(x))
}

func (x Uint16) tzcnt() int {
	return bits.TrailingZeros16(uint16(x))
}

func (x Uint16) Cmp(y Uint16) int {
	return cmp.Compare(x, y)
}

func (x Uint16) Test(y Uint16) bool {
	return x & y != 0
}

func (x Uint16) Eq(y Uint16) bool {
	return x == y
}

func (x Uint16) Neq(y Uint16) bool {
	return x != y
}

func (x Uint16) Lt(y Uint16) bool {
	return x < y
}

func (x Uint16) Lte(y Uint16) bool {
	return x <= y
}

func (x Uint16) Gt(y Uint16) bool {
	return x > y
}

func (x Uint16) Gte(y Uint16) bool {
	return x >= y
}

func (x Uint16) max(y Uint16) Uint16 {
	return max(x, y)
}

func (x Uint16) min(y Uint16) Uint16 {
	return min(x, y)
}

func (x Uint16) IsZero() bool {
	return x == 0
}

func (x Uint16) Compare(y Uint16) int {
	return x.Cmp(y)
}

func (x Uint16) Equal(y Uint16) bool {
	return x.Eq(y)
}

func (x Uint16) Less(y Uint16) bool {
	return x.Lt(y)
}
