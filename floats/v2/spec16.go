package floats

import (
	"github.com/puellanivis/math/bits/v2"
)

var _ = bits.UintSize

const (
	f16Width      = 16
	f16SignWidth  = 1
	f16ExpWidth   = 5
	f16MantWidth  = f16Width - f16SignWidth - f16ExpWidth // = 10
	f16GuardWidth = f16Width - f16MantWidth - 1           // = 5
)

type binary16 struct{}

func (binary16) width() int {
	return f16Width
}

func (binary16) signMask() bits.Uint16 {
	return bits.Pow2[bits.Uint16](f16Width - f16SignWidth)
}

func (s binary16) signBit(d bits.Uint16) bits.Uint16 {
	return d.And(s.signMask())
}

func (binary16) signShift() int {
	return f16Width - f16SignWidth
}

func (s binary16) sign(d bits.Uint16) bool {
	return d.Test(s.signMask())
}

func (binary16) magMask() bits.Uint16 {
	// 0b0_11111_1111111111
	return bits.Pow2m1[bits.Uint16](f16Width - f16SignWidth)
}

func (s binary16) mag(d bits.Uint16) bits.Uint16 {
	return d.And(s.magMask())
}

func (binary16) expWidth() int {
	return f16ExpWidth
}

func (binary16) expMask() bits.Uint16 {
	// 0b0_11111_0000000000
	return bits.Pow2m1[bits.Uint16](f16ExpWidth).Shl(f16MantWidth)
}

func (s binary16) expBits(d bits.Uint16) bits.Uint16 {
	return d.And(s.expMask())
}

func (binary16) expShift() int {
	return f16MantWidth
}

func (binary16) expMax() int {
	return (1 << f16ExpWidth) - 1
}

func (binary16) expBias() int {
	return (1 << (f16ExpWidth - 1)) - 1
}

func (s binary16) exp(d bits.Uint16) bits.Uint16 {
	return s.expBits(d).Shr(s.expShift())
}

func (binary16) mantWidth() int {
	return f16MantWidth
}

func (binary16) mantMask() bits.Uint16 {
	// 0b0_00000_1111111111
	return bits.Pow2m1[bits.Uint16](f16MantWidth)
}

func (s binary16) mantBits(d bits.Uint16) bits.Uint16 {
	return d.And(s.mantMask())
}

func (s binary16) mant(d bits.Uint16) bits.Uint16 {
	mant := s.mantBits(d).Shl(s.guardBits())

	if d.Test(s.expMask()) {
		return mant.Or(s.implicitBit())
	}

	return mant
}

func (binary16) implicitBit() bits.Uint16 {
	return bits.Pow2[bits.Uint16](f16Width - 1)
}

func (binary16) mantLSB() bits.Uint16 {
	return bits.Pow2[bits.Uint16](f16GuardWidth)
}

func (binary16) guardBits() int {
	return f16GuardWidth
}

func (s binary16) guardMask() bits.Uint16 {
	return bits.Pow2m1[bits.Uint16](f16GuardWidth)
}

func (s binary16) guardHalf() bits.Uint16 {
	return bits.Pow2[bits.Uint16](f16GuardWidth - 1)
}

func (s binary16) guard(d bits.Uint16) bits.Uint16 {
	return d.And(s.guardMask())
}

func (binary16) one() bits.Uint16 {
	// 0b0_01111_0000000000
	return bits.Pow2m1[bits.Uint16](f16ExpWidth - 1).Shl(f16ExpWidth)
}

func (binary16) inf(sign bool) bits.Uint16 {
	if sign {
		// 0b1_11111_0000000000
		return bits.Pow2m1[bits.Uint16](f16ExpWidth + 1).Shl(f16MantWidth)
	}

	// 0b0_11111_0000000000
	return bits.Pow2m1[bits.Uint16](f16ExpWidth).Shl(f16MantWidth)
}

func (binary16) qnan() bits.Uint16 {
	// 0b0_11111_1000000000
	return bits.Pow2m1[bits.Uint16](f16ExpWidth + 1).Shl(f16MantWidth - 1)
}
