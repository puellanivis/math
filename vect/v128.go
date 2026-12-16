package vect

import (
	"unsafe"
)

type v128 [16]byte

// V128 is a state of a set of 256 128-bit vector memory locations
// that can be used via XmmReg registers to perform vectorized operations.
type V128 struct{
	buf v128 // this buffer is here to allow for alignment of accesses into the following array.
	vmr [256]v128
}

// XmmReg is a vector register used to reference a specific memory location assigned to that register.
type XmmReg uint8

func align16[D any](p *v128) *D {
	return (*D)(unsafe.Pointer(uintptr(unsafe.Pointer(p)) &^ 0xF))
}

func (r *V128) get1(v XmmReg) *v128 {
	return align16[v128](&r.vmr[v])
}

func (r *V128) get2(v, u XmmReg) (a, b *v128) {
	return align16[v128](&r.vmr[v]), align16[v128](&r.vmr[u])
}

func (r *V128) get3(v, u, t XmmReg) (a, b, c *v128) {
	return align16[v128](&r.vmr[v]), align16[v128](&r.vmr[u]), align16[v128](&r.vmr[t])
}

func (r *V128) getps(v XmmReg) *Float32p4 {
	return align16[Float32p4](&r.vmr[v])
}

func (r *V128) getss(v XmmReg) *float32 {
	return align16[float32](&r.vmr[v])
}

func (r *V128) getqs(v XmmReg) *Quaternion32 {
	return align16[Quaternion32](&r.vmr[v])
}

func (r *V128) getpud(v XmmReg) *Uint32p4 {
	return align16[Uint32p4](&r.vmr[v])
}

func (r *V128) getsud(v XmmReg) *uint32 {
	return align16[uint32](&r.vmr[v])
}
