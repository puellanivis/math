package vect

import (
	"math"
)

// Quaternion32 is a quaternion of four float32 values upon which various quaternionized operations can be performed.
type Quaternion32 struct{
	W, X, Y, Z float32
}

func (v Quaternion32) bits() Uint32p4 {
	return Uint32p4{
		W: math.Float32bits(v.W),
		X: math.Float32bits(v.X),
		Y: math.Float32bits(v.Y),
		Z: math.Float32bits(v.Z),
	}
}

type H32 struct {
	r V128
}

// Load returns the components from the register d as a quaternion value.
func (h *H32) Load(v XmmReg) Quaternion32 {
	return *(h.r.getqs(v))
}

// LoadS returns the components from the register d as a quaternion value.
func (h *H32) LoadS(v XmmReg) float32 {
	return *(h.r.getss(v))
}

// Store writes the given quaternion value into the register d.
func (h *H32) Store(d XmmReg, val Quaternion32) {
	p := h.r.getqs(d)
	*p = val
}

// Zero writes the zero quaternion into the register d.
func (h *H32) Zero(d XmmReg) {
	zerops(h.r.get1(d))
}

// Splat writes the quaternion with f in all components into the register d.
func (h *H32) Splat(d XmmReg, f float32) {
	splatps(h.r.get1(d), f)
}

// Move writes the quaternion into the register d.
func (h *H32) Move(d, v XmmReg) {
	if d == v {
		return
	}
	movps(h.r.get2(d, v))
}

// Add writes the sum of the quaternions into the register d.
func (h *H32) Add(d, v, u XmmReg) {
	addps(h.r.get3(d, v, u))
}

// Sub writes the difference of the quaternions into the register d.
func (h *H32) Sub(d, v, u XmmReg) {
	subps(h.r.get3(d, v, u))
}

// Neg writes the negative of the quaternion into the register d.
func (h *H32) Neg(d, v XmmReg) {
	negps(h.r.get2(d, v))
}

// Conj writes the hamiltonian conjugate of the quaternion into the register d.
func (h *H32) Conj(d, v XmmReg) {
	conjps(h.r.get2(d, v))
}

// Abs writes the absolute value (also called the modulus) of the quaternion into the w component of register d.
// The x, y, and z components are set to zero.
func (h *H32) Abs(d, v XmmReg) {
	lenps(h.r.get2(d, v))
}

// Mul writes the product of the two quaternions into register d.
func (h *H32) Mul(d, v, u XmmReg) {
	qmulps(h.r.get3(d, v, u))
}

// Div writes the quotient of the two quaternions into register d.
func (h *H32) Div(d, v, u XmmReg) {
	qdivps(h.r.get3(d, v, u))
}

// Hamilton writes the hamiltonian quotient of the two quaternions into register d.
func (h *H32) Hamilton(d, v, u XmmReg) {
	hamilps(h.r.get3(d, v, u))
}
