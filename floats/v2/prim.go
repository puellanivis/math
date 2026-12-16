package floats

import (
	"cmp"

	"github.com/puellanivis/math/bits/v2"
)

type prim[RND RoundingMode, SPEC spec[D], D bits.Uint[D]] struct {
	sign bool
	exp  int
	mant D
}

func primFromMag[RND RoundingMode, SPEC spec[D], D bits.Uint[D]](spec SPEC, sign bool, mag D) prim[RND, SPEC, D] {
	exp, mant := normExpMant(spec, mag)

	return prim[RND, SPEC, D]{
		sign: sign,
		exp:  exp,
		mant: mant,
	}
}

func (x *prim[RND, SPEC, D]) cmp(y *prim[RND, SPEC, D]) int {
	if d := cmp.Compare(x.exp, y.exp); d != 0 {
		return d
	}

	return x.mant.Cmp(y.mant)
}

func (x *prim[RND, SPEC, D]) shr(spec SPEC, k int) {
	x.mant = rndShr(x.mant, k)
}

func (x *prim[RND, SPEC, D]) renorm(spec SPEC) {
	// no extra precision renorm necessary
}

func (x *prim[RND, SPEC, D]) add(spec SPEC, y *prim[RND, SPEC, D]) *prim[RND, SPEC, D] {
	if x.cmp(y) < 0 {
		x, y = y, x
	}

	y.shr(spec, x.exp-y.exp)

	if x.sign != y.sign {
		var borrow D
		x.mant, _ = bits.Sub(x.mant, y.mant, borrow)

		if x.mant.IsZero() {
			// Subtraction should not return negative zero.
			x.sign = false
		}

		return x
	}

	var carry D
	x.mant, carry = bits.Add(x.mant, y.mant, carry)

	x.exp += carry.Int()
	x.mant = x.mant.Or(carry)
	x.mant = bits.RotateLeft(x.mant, -carry.Int())
	return x
}

func (x *prim[RND, SPEC, D]) mul(spec SPEC, y *prim[RND, SPEC, D]) *prim[RND, SPEC, D] {
	x.sign = x.sign != y.sign
	x.exp += y.exp - spec.expBias() + 1
	var lo D
	x.mant, lo = bits.Mul(x.mant, y.mant)

	if !x.mant.Test(spec.implicitBit()) {
		x.mant = x.mant.Shl(1).Or(lo.Shr(spec.width() - 1))
		x.exp--
	}

	return x
}

func (x *prim[RND, SPEC, D]) div(spec SPEC, y *prim[RND, SPEC, D]) *prim[RND, SPEC, D] {
	x.sign = x.sign != y.sign
	x.exp -= y.exp - spec.expBias() + 1

	for x.mant.Gte(y.mant) {
		x.exp++
		x.shr(spec, 1)
	}

	var rem, zero D
	x.mant, rem = bits.Div(x.mant, zero, y.mant)

	if !rem.IsZero() {
		x.mant = x.mant.Or(bits.To[D](1))
	}

	return x
}

func (x prim[RND, SPEC, D]) encode(spec SPEC) D {
	var rnd RND
	return rndEncode(rnd, spec, x.sign, x.exp, x.mant)
}
