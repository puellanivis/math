package bits

import (
	"cmp"
	"fmt"
	"math/bits"
	"strconv"
)

type Uint32 uint32

func Uint32From[FROM integerType](from FROM) Uint32 {
	return Uint32(from)
}

func (x Uint32) Int() int {
	return int(x)
}

func (x Uint32) Uint() uint {
	return uint(x)
}

func (x Uint32) from(hi, lo uint64) Uint32 {
	return Uint32(lo)
}

func (x Uint32) to() (hi, lo uint64) {
	return 0, uint64(x)
}

func from32(x, y uint32) (xʹ, yʹ Uint32) {
	return Uint32(x), Uint32(y)
}

func (x Uint32) AppendText(b []byte) ([]byte, error) {
	return x.Append(b, 10)
}

func (x Uint32) Append(buf []byte, base int) ([]byte, error) {
	if base < 2 || base > len(digits) {
		return buf, fmt.Errorf("bits.Uint: illegal format base: %d", base)
	}

	return strconv.AppendUint(buf, uint64(x), base), nil
}

func (x Uint32) adc(y, carry Uint32) (sum, carryOut Uint32) {
	return from32(bits.Add32(uint32(x), uint32(y), uint32(carry)))
}

func (x Uint32) sbb(y, borrow Uint32) (diff, borrowOut Uint32) {
	return from32(bits.Sub32(uint32(x), uint32(y), uint32(borrow)))
}

func (x Uint32) mul(y Uint32) (hi, lo Uint32) {
	return from32(bits.Mul32(uint32(x), uint32(y)))
}

func (x Uint32) div(hi, y Uint32) (quo, rem Uint32) {
	return from32(bits.Div32(uint32(hi), uint32(x), uint32(y)))
}

func (x Uint32) rem(hi, y Uint32) Uint32 {
	return Uint32(bits.Rem32(uint32(hi), uint32(x), uint32(y)))
}

func (x Uint32) Add(y Uint32) Uint32 {
	return x+y
}

func (x Uint32) Sub(y Uint32) Uint32 {
	return x-y
}

func (x Uint32) Neg() Uint32 {
	return -x
}

func (x Uint32) Inc(delta int) Uint32 {
	return x+Uint32(delta)
}

func (x Uint32) Dec(delta int) Uint32 {
	return x-Uint32(delta)
}

func (x Uint32) Mul(y Uint32) Uint32 {
	return x*y
}

func (x Uint32) Div(y Uint32) Uint32 {
	return x/y
}

func (x Uint32) Mod(y Uint32) Uint32 {
	return x%y
}

func (x Uint32) And(y Uint32) Uint32 {
	return x & y
}

func (x Uint32) Or(y Uint32) Uint32 {
	return x | y
}

func (x Uint32) Xor(y Uint32) Uint32 {
	return x ^ y
}

func (x Uint32) AndNot(y Uint32) Uint32 {
	return x &^ y
}

func (x Uint32) Not() Uint32 {
	return ^x
}

func (x Uint32) maskInsert(y, mask Uint32) Uint32 {
	return (y & mask) | (x &^ mask)
}

func (x Uint32) rotl(k int) Uint32 {
	return Uint32(bits.RotateLeft32(uint32(x), k))
}

func (x Uint32) Shl(k int) Uint32 {
	return x << k
}

func (x Uint32) pow2() Uint32 {
	return 1 << x
}

func (x Uint32) Shr(k int) Uint32 {
	return x >> k
}

func (x Uint32) Sra(k int) Uint32 {
	return Uint32(int32(x) >> k)
}

func (x Uint32) len() int {
	return bits.Len32(uint32(x))
}

func (x Uint32) bswap() Uint32 {
	return Uint32(bits.ReverseBytes32(uint32(x)))
}

func (x Uint32) rbit() Uint32 {
	return Uint32(bits.Reverse32(uint32(x)))
}

func (x Uint32) lzcnt() int {
	return bits.LeadingZeros32(uint32(x))
}

func (x Uint32) popcnt() int {
	return bits.OnesCount32(uint32(x))
}

func (x Uint32) tzcnt() int {
	return bits.TrailingZeros32(uint32(x))
}

func (x Uint32) Cmp(y Uint32) int {
	return cmp.Compare(x, y)
}

func (x Uint32) Test(y Uint32) bool {
	return x & y != 0
}

func (x Uint32) Eq(y Uint32) bool {
	return x == y
}

func (x Uint32) Neq(y Uint32) bool {
	return x != y
}

func (x Uint32) Lt(y Uint32) bool {
	return x < y
}

func (x Uint32) Lte(y Uint32) bool {
	return x <= y
}

func (x Uint32) Gt(y Uint32) bool {
	return x > y
}

func (x Uint32) Gte(y Uint32) bool {
	return x >= y
}

func (x Uint32) max(y Uint32) Uint32 {
	return max(x, y)
}

func (x Uint32) min(y Uint32) Uint32 {
	return min(x, y)
}

func (x Uint32) IsZero() bool {
	return x == 0
}

func (x Uint32) Compare(y Uint32) int {
	return x.Cmp(y)
}

func (x Uint32) Equal(y Uint32) bool {
	return x.Eq(y)
}

func (x Uint32) Less(y Uint32) bool {
	return x.Lt(y)
}
