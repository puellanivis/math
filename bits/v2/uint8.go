package bits

import (
	"cmp"
	"fmt"
	"math/bits"
	"strconv"
)

type Uint8 uint8

func Uint8From[FROM integerType](from FROM) Uint8 {
	return Uint8(from)
}

func (x Uint8) Int() int {
	return int(x)
}

func (x Uint8) Uint() uint {
	return uint(x)
}

func (x Uint8) from(hi, lo uint64) Uint8 {
	return Uint8(lo)
}

func (x Uint8) to() (hi, lo uint64) {
	return 0, uint64(x)
}

func (x Uint8) AppendText(b []byte) ([]byte, error) {
	return x.Append(b, 10)
}

func (x Uint8) Append(buf []byte, base int) ([]byte, error) {
	if base < 2 || base > len(digits) {
		return buf, fmt.Errorf("bits.Uint: illegal format base: %d", base)
	}

	return strconv.AppendUint(buf, uint64(x), base), nil
}

func (x Uint8) adc(y, carry Uint8) (sum, carryOut Uint8) {
	tmp := uint(x) + uint(y) + uint(carry)
	sum = Uint8(tmp)
	carryOut = Uint8(tmp >> 8)
	return
}

func (x Uint8) sbb(y, borrow Uint8) (diff, borrowOut Uint8) {
	diff = x - y - borrow
	// The difference will underflow if the top bit of x is not set and thee top bit of y is set (^x & y)
	// or if they are the same (^(x ^ y)) and a borrow from the lower place happens.
	// If that borrow happens, the result will be 1 - 1 - 1 = 0 - 0 - 1 = 1 (& diff).
	borrowOut = ((^x & y) | (^(x ^ y) & diff)) >> 7
	return
}

func (x Uint8) mul(y Uint8) (hi, lo Uint8) {
	tmp := uint(x) * uint(y)
	hi, lo = Uint8(tmp >> 8), Uint8(tmp)
	return
}

func (x Uint8) div(hi, y Uint8) (quo, rem Uint8) {
	if y != 0 && y <= hi {
		panic(overflowError)
	}
	z := uint(hi)<<8 | uint(x)
	quo, rem = Uint8(z/uint(y)), Uint8(z%uint(y))
	return
}

func (x Uint8) rem(hi, y Uint8) Uint8 {
	z := uint(hi)<<8 | uint(x)
	return Uint8(z % uint(y))
}

func (x Uint8) Add(y Uint8) Uint8 {
	return x+y
}

func (x Uint8) Sub(y Uint8) Uint8 {
	return x-y
}

func (x Uint8) Neg() Uint8 {
	return -x
}

func (x Uint8) Inc(delta int) Uint8 {
	return x+Uint8(delta)
}

func (x Uint8) Dec(delta int) Uint8 {
	return x-Uint8(delta)
}

func (x Uint8) Mul(y Uint8) Uint8 {
	return x*y
}

func (x Uint8) Div(y Uint8) Uint8 {
	return x/y
}

func (x Uint8) Mod(y Uint8) Uint8 {
	return x%y
}

func (x Uint8) And(y Uint8) Uint8 {
	return x & y
}

func (x Uint8) Or(y Uint8) Uint8 {
	return x | y
}

func (x Uint8) Xor(y Uint8) Uint8 {
	return x ^ y
}

func (x Uint8) AndNot(y Uint8) Uint8 {
	return x &^ y
}

func (x Uint8) Not() Uint8 {
	return ^x
}

func (x Uint8) maskInsert(y, mask Uint8) Uint8 {
	return (y & mask) | (x &^ mask)
}

func (x Uint8) rotl(k int) Uint8 {
	return Uint8(bits.RotateLeft8(uint8(x), k))
}

func (x Uint8) Shl(k int) Uint8 {
	return x << k
}

func (x Uint8) pow2() Uint8 {
	return 1 << x
}

func (x Uint8) Shr(k int) Uint8 {
	return x >> k
}

func (x Uint8) Sra(k int) Uint8 {
	return Uint8(int8(x) >> k)
}

func (x Uint8) len() int {
	return bits.Len8(uint8(x))
}

func (x Uint8) bswap() Uint8 {
	return x
}

func (x Uint8) rbit() Uint8 {
	return Uint8(bits.Reverse8(uint8(x)))
}

func (x Uint8) lzcnt() int {
	return bits.LeadingZeros8(uint8(x))
}

func (x Uint8) popcnt() int {
	return bits.OnesCount8(uint8(x))
}

func (x Uint8) tzcnt() int {
	return bits.TrailingZeros8(uint8(x))
}

func (x Uint8) Cmp(y Uint8) int {
	return cmp.Compare(x, y)
}

func (x Uint8) Test(y Uint8) bool {
	return (x & y) != 0
}

func (x Uint8) Eq(y Uint8) bool {
	return x == y
}

func (x Uint8) Neq(y Uint8) bool {
	return x != y
}

func (x Uint8) Lt(y Uint8) bool {
	return x < y
}

func (x Uint8) Lte(y Uint8) bool {
	return x <= y
}

func (x Uint8) Gt(y Uint8) bool {
	return x > y
}

func (x Uint8) Gte(y Uint8) bool {
	return x >= y
}

func (x Uint8) max(y Uint8) Uint8 {
	return max(x, y)
}

func (x Uint8) min(y Uint8) Uint8 {
	return min(x, y)
}

func (x Uint8) IsZero() bool {
	return x == 0
}

func (x Uint8) Compare(y Uint8) int {
	return x.Cmp(y)
}

func (x Uint8) Equal(y Uint8) bool {
	return x.Eq(y)
}

func (x Uint8) Less(y Uint8) bool {
	return x.Lt(y)
}
