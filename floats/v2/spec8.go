package floats

import (
	"github.com/puellanivis/math/bits/v2"
)

var _ = bits.UintSize

const (
	f8p4Width      = 8
	f8p4SignWidth  = 1
	f8p4ExpWidth   = 4
	f8p4MantWidth  = f8p4Width - f8p4SignWidth - f8p4ExpWidth // = 3
	f8p4GuardWidth = f8p4Width - f8p4MantWidth - 1            // = 4
)

type binary8p4 struct{}

func (binary8p4) width() int {
	return f8p4Width
}

func (binary8p4) signMask() bits.Uint8 {
	return bits.Pow2[bits.Uint8](f8p4Width - f8p4SignWidth)
}

func (s binary8p4) signBit(d bits.Uint8) bits.Uint8 {
	return d.And(s.signMask())
}

func (binary8p4) signShift() int {
	return f8p4Width - f8p4SignWidth
}

func (s binary8p4) sign(d bits.Uint8) bool {
	return d.Test(s.signMask())
}

func (binary8p4) magMask() bits.Uint8 {
	// 0b0_11111_1111111111
	return bits.Pow2m1[bits.Uint8](f8p4Width - f8p4SignWidth)
}

func (s binary8p4) mag(d bits.Uint8) bits.Uint8 {
	return d.And(s.magMask())
}

func (binary8p4) expWidth() int {
	return f8p4ExpWidth
}

func (binary8p4) expMask() bits.Uint8 {
	// 0b0_1111_000
	return bits.Pow2m1[bits.Uint8](f8p4ExpWidth).Shl(f8p4MantWidth)
}

func (s binary8p4) expBits(d bits.Uint8) bits.Uint8 {
	return d.And(s.expMask())
}

func (binary8p4) expShift() int {
	return f8p4MantWidth
}

func (binary8p4) expMax() int {
	return (1 << f8p4ExpWidth) - 1
}

func (binary8p4) expBias() int {
	return (1 << (f8p4ExpWidth - 1)) - 1
}

func (s binary8p4) exp(d bits.Uint8) bits.Uint8 {
	return s.expBits(d).Shr(s.expShift())
}

func (binary8p4) mantWidth() int {
	return f8p4MantWidth
}

func (binary8p4) mantMask() bits.Uint8 {
	// 0b0_0000_111
	return bits.Pow2m1[bits.Uint8](f8p4MantWidth)
}

func (s binary8p4) mantBits(d bits.Uint8) bits.Uint8 {
	return d.And(s.mantMask())
}

func (s binary8p4) mant(d bits.Uint8) bits.Uint8 {
	mant := s.mantBits(d).Shl(s.guardBits())

	if d.Test(s.expMask()) {
		return mant.Or(s.implicitBit())
	}

	return mant
}

func (binary8p4) implicitBit() bits.Uint8 {
	return bits.Pow2[bits.Uint8](f8p4Width - 1)
}

func (binary8p4) mantLSB() bits.Uint8 {
	return bits.Pow2[bits.Uint8](f8p4GuardWidth)
}

func (binary8p4) guardBits() int {
	return f8p4GuardWidth
}

func (s binary8p4) guardMask() bits.Uint8 {
	return bits.Pow2m1[bits.Uint8](f8p4GuardWidth)
}

func (s binary8p4) guardHalf() bits.Uint8 {
	return bits.Pow2[bits.Uint8](f8p4GuardWidth - 1)
}

func (s binary8p4) guard(d bits.Uint8) bits.Uint8 {
	return d.And(s.guardMask())
}

func (binary8p4) one() bits.Uint8 {
	// 0b0_0111_000
	return bits.Pow2m1[bits.Uint8](f8p4ExpWidth - 1).Shl(f8p4ExpWidth)
}

func (binary8p4) inf(sign bool) bits.Uint8 {
	if sign {
		// 0b1_1111_000
		return bits.Pow2m1[bits.Uint8](f8p4ExpWidth + 1).Shl(f8p4MantWidth)
	}

	// 0b0_1111_000
	return bits.Pow2m1[bits.Uint8](f8p4ExpWidth).Shl(f8p4MantWidth)
}

func (binary8p4) qnan() bits.Uint8 {
	// 0b0_1111_100
	return bits.Pow2m1[bits.Uint8](f8p4ExpWidth + 1).Shl(f8p4MantWidth - 1)
}
