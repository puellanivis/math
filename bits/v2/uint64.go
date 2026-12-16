package bits

import (
	"cmp"
	"fmt"
	"math/bits"
	"strconv"
)

type Uint64 uint64

func Uint64From[FROM integerType](from FROM) Uint64 {
	return Uint64(from)
}

func (x Uint64) Int() int {
	return int(x)
}

func (x Uint64) Uint() uint {
	return uint(x)
}

func (x Uint64) from(hi, lo uint64) Uint64 {
	return Uint64(lo)
}

func (x Uint64) to() (hi, lo uint64) {
	return 0, uint64(x)
}

func from64(x, y uint64) (xʹ, yʹ Uint64) {
	return Uint64(x), Uint64(y)
}

func (x Uint64) AppendText(b []byte) ([]byte, error) {
	return x.Append(b, 10)
}

func (x Uint64) Append(buf []byte, base int) ([]byte, error) {
	if base < 2 || base > len(digits) {
		return buf, fmt.Errorf("bits.Uint: illegal format base: %d", base)
	}

	return strconv.AppendUint(buf, uint64(x), base), nil
}

func (x Uint64) adc(y, carry Uint64) (sum, carryOut Uint64) {
	return from64(bits.Add64(uint64(x), uint64(y), uint64(carry)))
}

func (x Uint64) sbb(y, borrow Uint64) (diff, borrowOut Uint64) {
	return from64(bits.Sub64(uint64(x), uint64(y), uint64(borrow)))
}

func (x Uint64) mul(y Uint64) (hi, lo Uint64) {
	return from64(bits.Mul64(uint64(x), uint64(y)))
}

func (x Uint64) div(hi, y Uint64) (quo, rem Uint64) {
	return from64(bits.Div64(uint64(hi), uint64(x), uint64(y)))
}

func (x Uint64) rem(hi, y Uint64) Uint64 {
	return Uint64(bits.Rem64(uint64(hi), uint64(x), uint64(y)))
}

func (x Uint64) Add(y Uint64) Uint64 {
	return x+y
}

func (x Uint64) Sub(y Uint64) Uint64 {
	return x-y
}

func (x Uint64) Neg() Uint64 {
	return -x
}

func (x Uint64) Inc(delta int) Uint64 {
	return x+Uint64(delta)
}

func (x Uint64) Dec(delta int) Uint64 {
	return x-Uint64(delta)
}

func (x Uint64) Mul(y Uint64) Uint64 {
	return x*y
}

func (x Uint64) Div(y Uint64) Uint64 {
	return x/y
}

func (x Uint64) Mod(y Uint64) Uint64 {
	return x%y
}

func (x Uint64) And(y Uint64) Uint64 {
	return x & y
}

func (x Uint64) Or(y Uint64) Uint64 {
	return x | y
}

func (x Uint64) Xor(y Uint64) Uint64 {
	return x ^ y
}

func (x Uint64) AndNot(y Uint64) Uint64 {
	return x &^ y
}

func (x Uint64) Not() Uint64 {
	return ^x
}

func (x Uint64) maskInsert(y, mask Uint64) Uint64 {
	return (y & mask) | (x &^ mask)
}

func (x Uint64) rotl(k int) Uint64 {
	return Uint64(bits.RotateLeft64(uint64(x), k))
}

func (x Uint64) Shl(k int) Uint64 {
	return x << k
}

func (x Uint64) pow2() Uint64 {
	return 1 << x
}

func (x Uint64) Shr(k int) Uint64 {
	return x >> k
}

func (x Uint64) Sra(k int) Uint64 {
	return Uint64(int64(x) >> k)
}

func (x Uint64) len() int {
	return bits.Len64(uint64(x))
}

func (x Uint64) bswap() Uint64 {
	return Uint64(bits.ReverseBytes64(uint64(x)))
}

func (x Uint64) rbit() Uint64 {
	return Uint64(bits.Reverse64(uint64(x)))
}

func (x Uint64) lzcnt() int {
	return bits.LeadingZeros64(uint64(x))
}

func (x Uint64) popcnt() int {
	return bits.OnesCount64(uint64(x))
}

func (x Uint64) tzcnt() int {
	return bits.TrailingZeros64(uint64(x))
}

func (x Uint64) Cmp(y Uint64) int {
	return cmp.Compare(x, y)
}

func (x Uint64) Test(y Uint64) bool {
	return x & y != 0
}

func (x Uint64) Eq(y Uint64) bool {
	return x == y
}

func (x Uint64) Neq(y Uint64) bool {
	return x != y
}

func (x Uint64) Lt(y Uint64) bool {
	return x < y
}

func (x Uint64) Lte(y Uint64) bool {
	return x <= y
}

func (x Uint64) Gt(y Uint64) bool {
	return x > y
}

func (x Uint64) Gte(y Uint64) bool {
	return x >= y
}

func (x Uint64) max(y Uint64) Uint64 {
	return max(x, y)
}

func (x Uint64) min(y Uint64) Uint64 {
	return min(x, y)
}

func (x Uint64) IsZero() bool {
	return x == 0
}

func (x Uint64) Compare(y Uint64) int {
	return x.Cmp(y)
}

func (x Uint64) Equal(y Uint64) bool {
	return x.Eq(y)
}

func (x Uint64) Less(y Uint64) bool {
	return x.Lt(y)
}
