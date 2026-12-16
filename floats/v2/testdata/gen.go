package testdata

import (
	"encoding/binary"
	"fmt"
	"math"
	"math/bits"
	"os"
)

var _ = binary.LittleEndian

const (
	//                    0_00000000_01111111111222222222233
	//                    0_12345678_90123456789012345678901
	mask32Sign = uint32(0b1_00000000_00000000000000000000000)
	mask32Exp  = uint32(0b0_11111111_00000000000000000000000)
	mask32Mant = uint32(0b0_00000000_11111111111111111111111)
	mask32Ibit = uint32(0b0_00000001_00000000000000000000000)

	//                    0_00000_0000111111
	//                    0_12345_6789012345
	mask16Sign = uint16(0b1_00000_0000000000)
	mask16Exp  = uint16(0b0_11111_0000000000)
	mask16Mant = uint16(0b0_00000_1111111111)
	mask16Ibit = uint16(0b0_00001_0000000000)

	implicitBit uint64 = 1 << 63
)

type floatN struct{
	mant uint64
	exp  int

	sign, zero, inf, nan bool
}

func (f *floatN) mant32() uint32 {
	return uint32(f.mant >> 32)
}

func (f *floatN) setMant32(u uint32) {
	f.mant = uint64(u) << 32
}

func (f *floatN) mant16() uint16 {
	return uint16(f.mant >> (32+16))
}

func (f *floatN) setMant16(u uint16) {
	f.mant = uint64(u) << (32+16)
}

func (f *floatN) renorm() {
	if f.mant == 0 {
		return
	}

	lzcnt := bits.LeadingZeros64(f.mant)

	f.mant <<= lzcnt
	f.exp -= lzcnt
}

func decode32(bits uint32) *floatN {

	sign := bits & mask32Sign == mask32Sign
	mag  := bits &^ mask32Sign

	exp  := int(bits >> 23) & 0xFF
	mant := (bits & mask32Mant) << 8

	if exp != 0 {
		mant |= mask32Sign
	} else {
		exp = 1
	}

	g := &floatN{
		exp:  exp - 127,

		sign: sign,
		zero: mag == 0,
		inf:  mag == mask32Exp,
		nan:  mag > mask32Exp,
	}

	g.setMant32(mant)
	g.renorm()

	return g
}

func encode32(g *floatN) uint32 {
	var f uint32
	if g.sign {
		f |= mask32Sign
	}

	switch {
	case g.zero:
		return f
	case g.inf:
		return f | mask32Exp
	}

	mant := g.mant32() >> 8

	if g.nan {
		return f | mask32Exp | (mant & mask32Mant)
	}

	exp := g.exp + 127
	switch {
	case exp <= 1:
		delta := 1 - exp
		if delta >= 32 {
			// This would unconditionally right-shift mant to zero.
			return f
		}

		mant >>= delta

		// If exp <= 1, then we’re subnormal or not, depending on the implicit bit,
		// which will conveniently populate the exponent properly.
		return f | mant

	case exp > 0xFE:
		// overflow to infinity
		return f | mask32Exp
	}

	return f | uint32(exp << 23) | (mant & mask32Mant)
}


func decode16(bits uint16) *floatN {
	sign := bits & mask16Sign == mask16Sign
	mag  := bits &^ mask16Sign

	exp  := int(bits >> 10) & 0x1F
	mant := (bits & mask16Mant) << 5

	if exp != 0 {
		mant |= mask16Sign
	} else {
		exp = 1
	}

	g := &floatN{
		exp:  exp - 15,

		sign: sign,
		zero: mag == 0,
		inf:  mag == mask16Exp,
		nan:  mag > mask16Exp,
	}

	g.setMant16(mant)
	g.renorm()

	return g
}

func encode16(g *floatN) uint16 {
	var f uint16
	if g.sign {
		f |= mask16Sign
	}

	switch {
	case g.zero:
		return f
	case g.inf:
		return f | mask16Exp
	}

	mant := g.mant16() >> 5

	if g.nan {
		return f | mask16Exp | (mant & mask16Mant)
	}

	exp := g.exp + 15
	switch {
	case exp <= 1:
		delta := 1 - exp
		if delta >= 16 {
			// This would unconditionally right-shift mant to zero.
			return f
		}

		mant >>= delta

		// If exp <= 1, then we’re subnormal or not, depending on the implicit bit,
		// which will conveniently populate the exponent properly.
		return f | mant

	case exp > 0x1E:
		// overflow to infinity
		return f | mask16Exp
	}

	return f | uint16(exp << 10) | (mant & mask16Mant)
}

func toFloat32(f uint16) float32 {
	return math.Float32frombits(encode32(decode16(f)))
}

func toFloat16(f float32) uint16 {
	return encode16(decode32(math.Float32bits(f)))
}

var allUint16 = makeAllUint16()

func makeAllUint16() []uint16 {
	var all []uint16

	for u := range 1<<16 {
		all = append(all, uint16(u))
	}

	return all
}

func GenerateConvert() {
	f, err := os.Create("convert.data")
	if err != nil {
		panic(err)
	}

	for _, u := range allUint16 {
		g := toFloat32(u)

		fmt.Fprintf(f, `%x`, g)
		fmt.Fprintln(f)
	}
}

func GenerateFadd() {
	/* f, err := os.Create("fadd.data")
	if err != nil {
		panic(err)
	}

	var buf [2]byte //*/

	for _, u := range allUint16 {
		g := toFloat32(u)

		for _, v := range allUint16 {
			h := toFloat32(v)

			r := toFloat16(g + h)

			_ = r

			//binary.LittleEndian.PutUint16(buf[:], r)
			//f.Write(buf[:])
		}
	}
}
