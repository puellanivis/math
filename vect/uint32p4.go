package vect

type Uint32p4 struct{
	W, X, Y, Z uint32
}

// LoadUint32p4 returns the components from the register d as a vector value.
func (s *V128) LoadUint32p4(v XmmReg) Uint32p4 {
	return *(s.getpud(v))
}

// LoadUint32 returns the w component from the register d as a a float32 value.
func (s *V128) LoadUint32(v XmmReg) uint32 {
	return *(s.getsud(v))
}

// StoreUint32p4 writes the components from the given vector value into the corresponding component of the register d.
func (s *V128) StoreUint32p4(d XmmReg, val Uint32p4) {
	p := s.getpud(d)
	*p = val
}


