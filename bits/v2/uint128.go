package bits

import (
	"cmp"
	"fmt"
	"math/bits"
	"strconv"
)

const wordsPerUint128 = 128 / bits.UintSize

// Uint128 defines a 128 bit unsigned integer.
type Uint128 struct{
	Hi, Lo uint64
}

func Uint128From[FROM integerType](from FROM) Uint128 {
	return Uint128{Lo: uint64(from)}
}

func (x Uint128) Int() int {
	return int(x.Lo)
}

func (x Uint128) Uint() uint {
	return uint(x.Lo)
}

func exts128(x int) Uint128 {
	return Uint128{
		Hi: uint64(int64(x) >> 63),
		Lo: uint64(x),
	}
}

func (x Uint128) from(hi, lo uint64) Uint128 {
	return Uint128{Hi: hi, Lo: lo}
}

func (x Uint128) to() (hi, lo uint64) {
	return x.Hi, x.Lo
}

func (x Uint128) AppendText(b []byte) ([]byte, error) {
	return x.Append(b, 10)
}

const digits = "0123456789abcdefghijklmnopqrstuvwxyz"

func (x Uint128) Append(buf []byte, base int) ([]byte, error) {
	if base < 2 || base > len(digits) {
		return buf, fmt.Errorf("bits.Uint: illegal format base: %d", base)
	}

	i := x.len()
	if i <= 64 {
		return strconv.AppendUint(buf, x.Lo, base), nil
	}

	var a [128+1]byte

	b := Uint128{ Lo: uint64(base) }

	for x.Hi != 0 {
		i--
		q, r := x.div(Uint128{}, b)
		a[i] = digits[r.Int()]
		x = q
	}

	for x.Lo >= b.Lo {
		i--
		q := x.Lo / b.Lo
		a[i] = digits[x.Lo-q*b.Lo]
		x.Lo = q
	}

	i--
	a[i] = digits[x.Lo]
	
	return append(buf, a[i:]...), nil
}

func (x Uint128) adc(y, carry Uint128) (sum, carryOut Uint128) {
	sum.Lo, carryOut.Lo = bits.Add64(x.Lo, y.Lo, carry.Lo)
	sum.Hi, carryOut.Lo = bits.Add64(x.Hi, y.Hi, carryOut.Lo)
	return
}

func (x Uint128) sbb(y, borrow Uint128) (diff, borrowOut Uint128) {
	diff.Lo, borrowOut.Lo = bits.Sub64(x.Lo, y.Lo, borrow.Lo)
	diff.Hi, borrowOut.Lo = bits.Sub64(x.Hi, y.Hi, borrowOut.Lo)
	return
}

func (x Uint128) mul(y Uint128) (hi, lo Uint128) {
	lo.Hi, lo.Lo = bits.Mul64(x.Lo, y.Lo)
	hi.Hi, hi.Lo = bits.Mul64(x.Hi, y.Hi)

	var th, tl, carry uint64

	th, tl = bits.Mul64(x.Lo, y.Hi)
	lo.Hi, carry = bits.Add64(lo.Hi, tl, 0)
	hi.Lo, carry = bits.Add64(hi.Lo, th, carry)
	hi.Hi, _ = bits.Add64(hi.Hi, 0, carry)

	th, tl = bits.Mul64(x.Hi, y.Lo)
	lo.Hi, carry = bits.Add64(lo.Hi, tl, 0)
	hi.Lo, carry = bits.Add64(hi.Lo, th, carry)
	hi.Hi, _ = bits.Add64(hi.Hi, 0, carry)

	return
}

func (x Uint128) shl64() Uint128 {
	return Uint128{ Hi: x.Lo }
}

func (x Uint128) mask64() Uint128 {
	return Uint128{ Lo: x.Lo }
}

func (x Uint128) shr64() Uint128 {
	return Uint128{ Lo: x.Hi }
}

// div64 divides a 192-bit unsigned integer by a 64-bit unsigned integer.
func (x Uint128) div64(hi uint64, y uint64) (quo Uint128, rem uint64) {
	quo.Hi, rem = bits.Div64(hi, x.Hi, y)
	quo.Lo, rem = bits.Div64(rem, x.Lo, y)
	return
}

// rem64 returns the remainder of a 192-bit unsigned integer by a 64-bit unsigned integer.
func (x Uint128) rem64(hi uint64, y uint64) uint64 {
	rem := bits.Rem64(hi, x.Hi, y)
	rem = bits.Rem64(rem, x.Lo, y)
	return rem
}

func (x Uint128) div(hi, y Uint128) (quo, rem Uint128) {
	if y.Hi == 0 { // If the divisor is 64-bit, we can just chain 64-bit divides.
		if y.Lo == 0 {
			panic(divideError)
		}

		if hi.Hi != 0 {
			panic(overflowError)
		}

		// simple 192:64-bit division
		quo, r := x.div64(hi.Lo, y.Lo)
		return quo, Uint128{ Lo: r }
	}

	// We know y != 0
	if y.Lte(hi) {
		panic(overflowError)
	}

	var carry uint64

	s := y.lzcnt()
	y = y.Shl(s)

	yn1 := y.Hi
	yn0 := y.mask64()
	un32 := hi.Shl(s).Or(x.Shr(128-s))
	un10 := x.Shl(s)
	un1 := un10.Hi
	un0 := un10.Lo
	q1, r := un32.div64(0, yn1)
	rhat := Uint128{ Hi: r, Lo: un1 }

	for q1.Hi != 0 || q1.Mul(yn0).Gt(rhat) {
		q1 = q1.Dec(1)
		rhat.Hi, carry = bits.Add64(rhat.Hi, yn1, 0)
		if carry != 0 {
			break
		}
	}

	un21 := Uint128{ Hi: un32.Lo, Lo: un1 }.Sub(q1.Mul(y))
	q0, r := un21.div64(0, yn1)
	rhat = Uint128{ Hi: r, Lo: un0 }

	for q0.Hi != 0 || q0.Mul(yn0).Gt(rhat) {
		q0 = q0.Dec(1)
		rhat.Hi, carry = bits.Add64(rhat.Hi, yn1, 0)
		if carry != 0 {
			break
		}
	}

	quo = q1.shl64().Add(q0)
	rem = Uint128{ Hi: un21.Lo, Lo: un0}.Sub(q0.Mul(y)).Shr(s)
	return
}

func (x Uint128) rem(hi, y Uint128) Uint128 {
	if y.Hi == 0 { // If the divisor is 64-bit, we can just chain 64-bit divides.
		if y.Lo == 0 {
			panic(divideError)
		}

		return Uint128{ Lo: x.rem64(hi.rem64(0, y.Lo), y.Lo) }
	}

	var rem Uint128

	// We cannot use hi.Mod(y), because that calls hi.rem(Unt128{}, y)… that is, us.
	_, rem = hi.div(Uint128{}, y)
	_, rem = x.div(rem, y)
	return rem
}

func (x Uint128) Add(y Uint128) Uint128 {
	sum, _ := x.adc(y, Uint128{})
	return sum
}

func (x Uint128) Sub(y Uint128) Uint128 {
	diff, _ := x.sbb(y, Uint128{})
	return diff
}

func (x Uint128) Neg() Uint128 {
	if x.Lo == 0 {
		// Fun fact: negation never flips any zeros less significant than the least siginficant set bit.
		return Uint128{
			Hi: -x.Hi,
		}
	}

	// Fun fact: negation flips all of the bits more significant than the least significant set bit.
	return Uint128{
		Hi: ^x.Hi,
		Lo: -x.Lo,
	}
}

func (x Uint128) Inc(delta int) Uint128 {
	return x.Add(exts128(delta))
}

func (x Uint128) Dec(delta int) Uint128 {
	return x.Sub(exts128(delta))
}

func (x Uint128) Mul(y Uint128) Uint128 {
	hi, lo := bits.Mul64(x.Lo, y.Lo)
	hi += x.Lo * y.Hi
	hi += x.Hi * y.Lo
	return Uint128{ Hi: hi, Lo: lo }
}

func (x Uint128) Div(y Uint128) Uint128 {
	if y.Hi == 0 {
		quo, _ := bits.Div64(x.Hi, x.Lo, y.Lo)
		return Uint128{ Lo: quo }
	}

	quo, _ := x.div(Uint128{}, y)
	return quo
}

func (x Uint128) Mod(y Uint128) Uint128 {
	if y.Hi == 0 {
		return Uint128{
			Lo: bits.Rem64(x.Hi, x.Lo, y.Lo),
		}
	}

	return x.rem(Uint128{}, y)
}

func (x Uint128) And(y Uint128) Uint128 {
	return Uint128{
		Hi: x.Hi & y.Hi,
		Lo: x.Lo & y.Lo,
	}
}

func (x Uint128) Or(y Uint128) Uint128 {
	return Uint128{
		Hi: x.Hi | y.Hi,
		Lo: x.Lo | y.Lo,
	}
}

func (x Uint128) Xor(y Uint128) Uint128 {
	return Uint128{
		Hi: x.Hi ^ y.Hi,
		Lo: x.Lo ^ y.Lo,
	}
}

func (x Uint128) AndNot(y Uint128) Uint128 {
	return Uint128{
		Hi: x.Hi &^ y.Hi,
		Lo: x.Lo &^ y.Lo,
	}
}

func (x Uint128) Not() Uint128 {
	return Uint128{
		Hi: ^x.Hi,
		Lo: ^x.Lo,
	}
}

func (x Uint128) maskInsert(y, mask Uint128) Uint128 {
	return y.And(mask).Or(x.AndNot(mask))
}

func (x Uint128) rotl(k int) Uint128 {
	const n = 128
	s := uint(k) & (n-1)

	const half = 64

	if s >= half {
		s &= half-1
		return Uint128{
			Hi: (x.Lo << s) | (x.Hi >> (half-s)),
			Lo: (x.Hi << s) | (x.Lo >> (half-s)),
		}
	}

	return Uint128{
		Hi: (x.Hi << s) | (x.Lo >> (half-s)),
		Lo: (x.Lo << s) | (x.Hi >> (half-s)),
	}
}

func (x Uint128) Shl(k int) Uint128 {
	const half = 64

	if k >= half {
		k &= half-1
		return Uint128{
			Hi: x.Lo << k,
		}
	}

	return Uint128{
		Hi: x.Hi << k | x.Lo >> (half-k),
		Lo: x.Lo << k,
	}
}

func (x Uint128) pow2() Uint128 {
	if x.Hi != 0 {
		return Uint128{}
	}

	const half = 64
	k := x.Lo

	if k >= half {
		k -= half
		return Uint128{
			Hi: 1 << k,
		}
	}

	return Uint128{
		Lo: 1 << k,
	}
}

func (x Uint128) Shr(k int) Uint128 {
	const half = 64

	if k >= half {
		k -= half
		return Uint128{
			Lo: x.Hi >> k,
		}
	}

	return Uint128{
		Hi: x.Hi >> k,
		Lo: x.Hi << (half-k) | x.Lo >> k,
	}
}

func (x Uint128) Sra(k int) Uint128 {
	const half = 64

	if k >= half {
		k -= half
		return Uint128{
			Hi: uint64(int64(x.Hi) >> (half-1)),
			Lo: uint64(int64(x.Hi) >> k),
		}
	}

	return Uint128{
		Hi: uint64(int64(x.Hi) >> k),
		Lo: x.Hi << (half-k) | x.Lo >> k,
	}
}

func (x Uint128) len() int {
	if x.Hi != 0 {
		return bits.Len64(x.Hi) + 64
	}
	return bits.Len64(x.Lo)
}

func (x Uint128) bswap() Uint128 {
	return Uint128{
		Hi: bits.ReverseBytes64(x.Lo),
		Lo: bits.ReverseBytes64(x.Hi),
	}
}

func (x Uint128) rbit() Uint128 {
	return Uint128{
		Hi: bits.Reverse64(x.Lo),
		Lo: bits.Reverse64(x.Hi),
	}
}

func (x Uint128) lzcnt() int {
	if x.Hi != 0 {
		return bits.LeadingZeros64(x.Hi)
	}
	return bits.LeadingZeros64(x.Lo) + 64
}

func (x Uint128) popcnt() int {
	return bits.OnesCount64(x.Hi) + bits.OnesCount64(x.Lo)
}

func (x Uint128) tzcnt() int {
	if x.Lo != 0 {
		return bits.TrailingZeros64(x.Lo)
	}
	return bits.TrailingZeros64(x.Hi) + 64
}

func (x Uint128) Cmp(y Uint128) int {
	if hcmp := cmp.Compare(x.Hi, y.Hi); hcmp != 0 {
		return hcmp
	}
	return cmp.Compare(x.Lo, y.Lo)
}

func (x Uint128) Test(y Uint128) bool {
	return x.Hi & y.Hi != 0 || x.Lo & y.Lo != 0
}

func (x Uint128) Eq(y Uint128) bool {
	return x.Hi == y.Hi && x.Lo == y.Lo
}

func (x Uint128) Neq(y Uint128) bool {
	return !x.Eq(y)
}

func (x Uint128) Lt(y Uint128) bool {
	return x.Cmp(y) < 0
}

func (x Uint128) Lte(y Uint128) bool {
	return x.Cmp(y) <= 0
}

func (x Uint128) Gt(y Uint128) bool {
	return x.Cmp(y) > 0
}

func (x Uint128) Gte(y Uint128) bool {
	return x.Cmp(y) >= 1
}

func (x Uint128) max(y Uint128) Uint128 {
	if y.Gt(x) {
		return y
	}
	return x
}

func (x Uint128) min(y Uint128) Uint128 {
	if y.Lt(x) {
		return y
	}
	return x
}

func (x Uint128) IsZero() bool {
	return x.Hi == 0 && x.Lo == 0
}

func (x Uint128) Compare(y Uint128) int {
	return x.Cmp(y)
}

func (x Uint128) Equal(y Uint128) bool {
	return x.Eq(y)
}

func (x Uint128) Less(y Uint128) bool {
	return x.Lt(y)
}
