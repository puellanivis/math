package floats

import (
	"github.com/puellanivis/math/bits/v2"
)

var _ = bits.UintSize

const (
	f32Width      = 32
	f32SignWidth  = 1
	f32ExpWidth   = 8
	f32MantWidth  = f32Width - f32SignWidth - f32ExpWidth // = 23
	f32GuardWidth = f32Width - f32MantWidth - 1           // = 8
)

type binary32 struct{}

func (binary32) width() int {
	return f32Width
}

func (binary32) signMask() bits.Uint32 {
	// 0b1_00000_0000000000
	return bits.Pow2[bits.Uint32](f32Width - f32SignWidth)
}

func (s binary32) signBit(d bits.Uint32) bits.Uint32 {
	return d.And(s.signMask())
}

func (binary32) signShift() int {
	return f32Width - f32SignWidth
}

func (s binary32) sign(d bits.Uint32) bool {
	return d.Test(s.signMask())
}

func (binary32) magMask() bits.Uint32 {
	// 0b0_11111_1111111111
	return bits.Pow2m1[bits.Uint32](f32Width - f32SignWidth)
}

func (s binary32) mag(d bits.Uint32) bits.Uint32 {
	return d.And(s.magMask())
}

func (binary32) expWidth() int {
	return f32ExpWidth
}

func (binary32) expMask() bits.Uint32 {
	// 0b0_11111_0000000000
	return bits.Pow2m1[bits.Uint32](f32ExpWidth).Shl(f32MantWidth)
}

func (s binary32) expBits(d bits.Uint32) bits.Uint32 {
	return d.And(s.expMask())
}

func (binary32) expShift() int {
	return f32MantWidth
}

func (binary32) expMax() int {
	return (1 << f32ExpWidth) - 1
}

func (binary32) expBias() int {
	return (1 << (f32ExpWidth - 1)) - 1
}

func (s binary32) exp(d bits.Uint32) bits.Uint32 {
	return s.expBits(d).Shr(s.expShift())
}

func (binary32) mantWidth() int {
	return f32MantWidth
}

func (binary32) mantMask() bits.Uint32 {
	// 0b0_00000_1111111111
	return bits.Pow2m1[bits.Uint32](f32MantWidth)
}

func (s binary32) mantBits(d bits.Uint32) bits.Uint32 {
	return d.And(s.mantMask())
}

func (s binary32) mant(d bits.Uint32) bits.Uint32 {
	mant := s.mantBits(d).Shl(s.guardBits())

	if d.Test(s.expMask()) {
		return mant.Or(s.implicitBit())
	}

	return mant
}

func (binary32) implicitBit() bits.Uint32 {
	return bits.Pow2[bits.Uint32](f32Width - 1)
}

func (binary32) mantLSB() bits.Uint32 {
	return bits.Pow2[bits.Uint32](f32GuardWidth)
}

func (binary32) guardBits() int {
	return f32GuardWidth
}

func (s binary32) guardMask() bits.Uint32 {
	return bits.Pow2m1[bits.Uint32](f32GuardWidth)
}

func (s binary32) guardHalf() bits.Uint32 {
	return bits.Pow2[bits.Uint32](f32GuardWidth - 1)
}

func (s binary32) guard(d bits.Uint32) bits.Uint32 {
	return d.And(s.guardMask())
}

func (binary32) one() bits.Uint32 {
	// 0b0_01111_0000000000
	return bits.Pow2m1[bits.Uint32](f32ExpWidth - 1).Shl(f32ExpWidth)
}

func (binary32) inf(sign bool) bits.Uint32 {
	if sign {
		// 0b1_11111_0000000000
		return bits.Pow2m1[bits.Uint32](f32ExpWidth + 1).Shl(f32MantWidth)
	}

	// 0b0_11111_0000000000
	return bits.Pow2m1[bits.Uint32](f32ExpWidth).Shl(f32MantWidth)
}

func (binary32) qnan() bits.Uint32 {
	// 0b0_11111_1000000000
	return bits.Pow2m1[bits.Uint32](f32ExpWidth + 1).Shl(f32MantWidth - 1)
}
