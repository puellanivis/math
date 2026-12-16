package vect

import (
	"math"
)

// Float32p4 is a vector of four float32 values upon which various vectorized operations can be performed.
type Float32p4 struct{
	W, X, Y, Z float32
}

func (v Float32p4) bits() Uint32p4 {
	return Uint32p4{
		W: math.Float32bits(v.W),
		X: math.Float32bits(v.X),
		Y: math.Float32bits(v.Y),
		Z: math.Float32bits(v.Z),
	}
}

// LoadPS returns the components from the register d as a vector value.
func (s *V128) LoadPS(v XmmReg) Float32p4 {
	return *(s.getps(v))
}

// LoadSS returns the w component from the register d as a a float32 value.
func (s *V128) LoadSS(v XmmReg) float32 {
	return *(s.getss(v))
}

// StorePS writes the components from the given vector value into the corresponding component of the register d.
func (s *V128) StorePS(d XmmReg, val Float32p4) {
	p := s.getps(d)
	*p = val
}

func zerops(d *v128)

// ZeroPS writes the value zero into all components of the register d.
// This means this is equivalent to clearing all bits of d.
func (s *V128) ZeroPS(d XmmReg) {
	zerops(s.get1(d))
}

func zero3ps(d, u, v *v128)

// zero3ps writes the value zero into all components of the register d.
func (s *V128) zero3ps(d, u, v XmmReg) {
	zero3ps(s.get3(d, u, v))
}

func splatps(d *v128, f float32)

// SplatPS writes the value of f into all components of the register d.
func (s *V128) SplatPS(d XmmReg, f float32) {
	splatps(s.get1(d), f)
}

func splatwps(d, v *v128)

// SplatWPS writes the w component of the vector into all components of the register d.
func (s *V128) SplatWPS(d, v XmmReg) {
	splatwps(s.get2(d, v))
}

func splatxps(d, v *v128)

// SplatXPS writes the x component of the vector into all components of the register d.
func (s *V128) SplatXPS(d, v XmmReg) {
	splatxps(s.get2(d, v))
}

func splatyps(d, v *v128)

// SplatYPS writes the y component of the vector into all components of the register d.
func (s *V128) SplatYPS(d, v XmmReg) {
	splatyps(s.get2(d, v))
}

func splatzps(d, v *v128)

// SplatZPS writes the z component of the vector into all components of the register d.
func (s *V128) SplatZPS(d, v XmmReg) {
	splatzps(s.get2(d, v))
}

func movps(d, v *v128)

// MovePS writes the vector into the register d.
func (s *V128) MovePS(d, v XmmReg) {
	if d == v {
		return
	}
	movps(s.get2(d, v))
}

func addps(d, v, u *v128)

// AddPS writes the sum of the components of the vectors into the corresponding components of register d.
func (s *V128) AddPS(d, v, u XmmReg) {
	addps(s.get3(d, v, u))
}

func subps(d, v, u *v128)

// SubPS writes the difference of the components of the vectors into the corresponding components of register d.
func (s *V128) SubPS(d, v, u XmmReg) {
	subps(s.get3(d, v, u))
}

func negps(d, v *v128)

// NegPS writes the negative value of the components of the vector into the corresponding components of register d.
func (s *V128) NegPS(d, v XmmReg) {
	negps(s.get2(d, v))
}

func conjps(d, v *v128)

// ConjPS writes the hamiltonian conjucate of the vector into the register d.
func (s *V128) ConjPS(d, v XmmReg) {
	conjps(s.get2(d, v))
}

func absps(d, v *v128)

// AbsPS writes the absolute value of the components of the vector into the corresponding components of register d.
func (s *V128) AbsPS(d, v XmmReg) {
	absps(s.get2(d, v))
}

func minps(d, v, u *v128)

// MinPS writes the lesser of the components of the vectors into the corresponding components of register d.
// If one of the components is a NaN, then the other value will be written.
func (s *V128) MinPS(d, v, u XmmReg) {
	minps(s.get3(d, v, u))
}

func maxps(d, v, u *v128)

// MaxPS writes the greater of the components of the vectors into the corresponding components of register d.
// If one of the components is a NaN, then the other value will be written.
func (s *V128) MaxPS(d, v, u XmmReg) {
	maxps(s.get3(d, v, u))
}

func mulps(d, v, u *v128)

// MulPS writes the products of the components of the vectors into the corresponding components of register d.
func (s *V128) MulPS(d, v, u XmmReg) {
	mulps(s.get3(d, v, u))
}

func divps(d, v, u *v128)

// DivPS writes the quotients of the components of the vectors into the corresponding components of register d.
func (s *V128) DivPS(d, v, u XmmReg) {
	divps(s.get3(d, v, u))
}

func sqrtps(d, v *v128)

// SqrtPS writes the square roots of the components of the vector into the corresponding components of register d.
func (s *V128) SqrtPS(d, v XmmReg) {
	sqrtps(s.get2(d, v))
}

func rsqrtps(d, v *v128)

// RSqrtPS writes the reciprocals of square roots of the components of the vector
// into the corresponding components of register d.
func (s *V128) RSqrtPS(d, v XmmReg) {
	rsqrtps(s.get2(d, v))
}

func rcpps(d, v *v128)

// RcpPS writes the reciprocals of the components of the vector into the corresponding components of register d.
func (s *V128) RcpPS(d, v XmmReg) {
	rcpps(s.get2(d, v))
}

func notps(d, v *v128)

// NotPS writes the 1's complement of the vector into register d.
func (s *V128) NotPS(d, v XmmReg) {
	notps(s.get2(d, v))
}

func andps(d, v, u *v128)

// AndPS writes the bitwise and of the vectors into register d.
func (s *V128) AndPS(d, v, u XmmReg) {
	andps(s.get3(d, v, u))
}

func andnps(d, v, u *v128)

// AndNPS writes the bitwise and of the v vector and the 1's complement of the u vector into register d.
func (s *V128) AndNPS(d, v, u XmmReg) {
	andnps(s.get3(d, v, u))
}

func orps(d, v, u *v128)

// OrPS writes the bitwise inclusive-or of the vectors into register d.
func (s *V128) OrPS(d, v, u XmmReg) {
	orps(s.get3(d, v, u))
}

func xorps(d, v, u *v128)

// XorPS writes the bitwise exclusive-or of the vectors into register d.
func (s *V128) XorPS(d, v, u XmmReg) {
	xorps(s.get3(d, v, u))
}

func cmpeqps(d, v, u *v128)

// CmpEqPS compares the components of the vectors, and writes all 1-bits in the corresponding component of register d,
// when the v component is equal to the u component.
func (s *V128) CmpEqPS(d, v, u XmmReg) {
	cmpeqps(s.get3(d, v, u))
}

func cmpneqps(d, v, u *v128)

// CmpNeqPS compares the components of the vectors, and writes all 1-bits in the corresponding component of register d,
// when the v component is not equal to the u component.
func (s *V128) CmpNeqPS(d, v, u XmmReg) {
	cmpeqps(s.get3(d, v, u))
}

func cmpltps(d, v, u *v128)

// CmpLtPS compares the components of the vectors, and writes all 1-bits in the corresponding component of register d,
// when the v component is less than the u component.
func (s *V128) CmpLtPS(d, v, u XmmReg) {
	cmpltps(s.get3(d, v, u))
}

func cmpgtps(d, v, u *v128)

// CmpGtPS compares the components of the vectors, and writes all 1-bits in the corresponding component of register d,
// when the v component is greater than the u component.
func (s *V128) CmpGtPS(d, v, u XmmReg) {
	cmpgtps(s.get3(d, v, u))
}

func cmplteps(d, v, u *v128)

// CmpLtePS compares the components of the vectors, and writes all 1-bits in the corresponding component of register d,
// when the v component is lesser than or equal to the u component.
func (s *V128) CmpLtePS(d, v, u XmmReg) {
	cmplteps(s.get3(d, v, u))
}

func cmpgteps(d, v, u *v128)

// CmpGtePS compares the components of the vectors, and writes all 1-bits in the corresponding component of register d,
// when the v component is greater than or equal to the u component.
func (s *V128) CmpGtePS(d, v, u XmmReg) {
	cmpgteps(s.get3(d, v, u))
}

func cmpunordps(d, v, u *v128)

// CmpUnordPS compares the components of the vectors, and writes all 1-bits in the corresponding component of register d,
// when the components are unordered (that is, either is NaN).
func (s *V128) CmpUnordPS(d, v, u XmmReg) {
	cmpunordps(s.get3(d, v, u))
}

func cmpordps(d, v, u *v128)

// CmpOrdPS compares the components of the vectors, and writes all 1-bits in the corresponding component of register d,
// when the components are ordered (that is, neither is NaN).
func (s *V128) CmpOrdPS(d, v, u XmmReg) {
	cmpordps(s.get3(d, v, u))
}

func haddps(d, v *v128)

// HAddPS writes the horizontal sum of the components of the vector into the w component of register d.
// The x, y, and z components are set to zero.
//
// HAddPS = w + x + y + z
func (s *V128) HAddPS(d, v XmmReg) {
	haddps(s.get2(d, v))
}

func hsubps(d, v *v128)

// HSubPS writes the horizontal difference of the components of the vector into the w component of register d.
// The x, y, and z components are set to zero.
//
// HSubPS = w - x - y - z
func (s *V128) HSubPS(d, v XmmReg) {
	hsubps(s.get2(d, v))
}

func addsubps(d, v, u *v128)

// AddSubPS writes the alternating difference and sum of components into register d.
// The w, and y components are subtracted, and the x, and z components are added.
func (s *V128) AddSubPS(d, v, u XmmReg) {
	addsubps(s.get3(d, v, u))
}

func dotps(d, v, u *v128)

// DotPS writes the dot product of the vectors into the w component of register d.
// The x, y, and z components are set to zero.
func (s *V128) DotPS(d, v, u XmmReg) {
	dotps(s.get3(d, v, u))
}

func lenps(d, v *v128)

// LenPS writes the length of the vector into the w component of register d.
// The x, y, and z components are set to zero.
func (s *V128) LenPS(d, v XmmReg) {
	lenps(s.get2(d, v))
}

func normps(d, v *v128)

// NormalizePS writes the unit-length vector coinciding with the vector into register d.
func (s *V128) NormalizePS(d, v XmmReg) {
	normps(s.get2(d, v))
}

func crossps(d, v, u *v128)

// CrossPS writes the cross product pseudo-vector from the x, y, and z components of the two registers into register d.
func (s *V128) CrossPS(d, v, u XmmReg) {
	crossps(s.get3(d, v, u))
}

func qmulps(d, v, u *v128)

// QMulPS writes the quaternion multiplicative product of the two vectors into register d.
func (s *V128) QMulPS(d, v, u XmmReg) {
	qmulps(s.get3(d, v, u))
}

func qdivps(d, v, u *v128)

// QDivPS writes the quaternion multiplicative quotient of the two vectors into register d.
func (s *V128) QDivPS(d, v, u XmmReg) {
	qdivps(s.get3(d, v, u))
}

func hamilps(d, v, u *v128)

// HamiltonPS writes the hamiltonian product of the two vectors into register d.
func (s *V128) HamiltonPS(d, v, u XmmReg) {
	hamilps(s.get3(d, v, u))
}
