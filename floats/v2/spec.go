package floats

import (
	"github.com/puellanivis/math/bits/v2"
)

var _ = bits.UintSize

type spec[D bits.Uint[D]] interface {
	width() int

	signMask() D
	signBit(D) D
	signShift() int
	sign(D) bool

	magMask() D
	mag(D) D

	expWidth() int
	expMask() D
	expBits(D) D
	expShift() int
	expMax() int
	expBias() int
	exp(D) D

	mantWidth() int
	mantMask() D
	mantBits(D) D
	mant(D) D

	implicitBit() D
	mantLSB() D

	guardBits() int
	guardMask() D
	guardHalf() D
	guard(D) D

	one() D
	inf(sign bool) D
	qnan() D
}
