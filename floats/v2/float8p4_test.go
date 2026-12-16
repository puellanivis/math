package floats

import (
	"fmt"
	"math"
	"testing"

	"github.com/puellanivis/math/bits/v2"
)

func Float8p4FromFloat(f float32) Float8p4 {
	return Float8p4{
		datum: convert[RoundTiesToEven, binary8p4](binary32{}, bits.To[bits.Uint32](math.Float32bits(f))),
	}
}

func TestFloat8p4Numbers(t *testing.T) {
	type test struct {
		name string
		in   float32
		bits uint8
	}

	tests := []test{
		{"zero", 0, 0},
		{"one", 1, 0x38},
		{"two-tiny", 0x1.fp0, 0x40}, // rounding required
		{"neg one", -1, 0xb8},
		{"pi", math.Pi, 0x45}, // 0x1.92p1 = 0b1.1001_0010p1 = 0_1000_100:1001 → rounds up to 0_1000_101
		{"1p-6", 0x1p-6, 0x08},
		{"1p-7", 0x1p-7, 0x04},
		{"1p-8", 0x1p-8, 0x02},
		{"1p-9", 0x1p-9, 0x01},       // smallest non-zero float8p4: 0b0_0000_001:00

		// These require at least one guard bit to round correctly.
		{"1.8p-9", 0x1.8p-9, 0x02},   // half rounds towards even:   0b0_00000_001:10
		{"1p-10", 0x1p-10, 0x0000},   // half rounds towards even:   0b0_00000_000:10
		{"1p-11", 0x1p-11, 0x0000},   // less than half rounds down: 0b0_00000_000:01

		// These require more than one guard bit to round correctly.
		{"1.Cp-9", 0x1.Cp-9, 0x02},   // greater than half rounds up 0b0_00000_001:11
		{"1.4p-9", 0x1.4p-9, 0x01},   // less than half rounds down  0b0_00000_001:01
		{"1.8p-10", 0x1.8p-10, 0x01}, // greater than half rounds up 0b0_00000_000:11

		// There should be just enough easily available guard bits (exponent bits) to correctly round this.
 		// 0b0_0000_000:1001
		{"1p-10+guard", 0x1.2p-10, 0x01},

		// This should be just beyond the limit of easily available guard bits to round correctly.
 		// 0b0_0000_000:10000:1
		{"1p-10+guard", 0x1.1p-10, 0x01},

		// This is the limit of the bits of precision available in a float32 to round correctly.
		// 0b0_00000_000:1000:000000000000000000000000001
		{"1p-10+ε", 0x1.000002p-10, 0x0001},
	}

	float32BitFields := func(f float32) string {
		s := fmt.Sprintf("%032b", math.Float32bits(f))
		sign, s := s[:1], s[1:]
		exp, s := s[:8], s[8:]
		mant := s
		return fmt.Sprintf("0b%s_%s_%s", sign, exp, mant)
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Logf("in: %s", float32BitFields(tt.in))

			f := To[Float8p4](tt.in)

			f32 := f.Float32()
			f32m1, f32p1 := f.NextDown().Float32(), f.NextUp().Float32()

			if !(f32m1 < tt.in) {
				t.Errorf("NextDown(%x) expected %x < %x", f, f32m1, tt.in)
			}

			if !(tt.in < f32p1) {
				t.Errorf("NextUp(%x) expected %x < %x", f, tt.in, f32p1)
			}

			bits := f.Bits()

			t.Logf("e:\n%.4e\n%.4e", f, f32)
			t.Logf("x:\n%.3x\n%.3x", f, f32)
			t.Logf("b:\n%b\n%b", f, f32)
			t.Logf("#v:\n%#v\n%s", f, float32BitFields(f32))
			t.Logf("bits:\n%#02x\n%#02x", f.bits(), tt.bits)

			if bits != tt.bits {
				t.Errorf("Float8p4FromFloat(%x) = %02x, but expected %02x", tt.in, bits, tt.bits)
			}
		})
	}
}

func TestFloat8p4OpAdd(t *testing.T) {
	type test struct {
		name string
		x, y float32
		bits uint16
	}

	negZ := math.Float32frombits(1 << 31)
	negInf := math.Float32frombits(uint32(binary32{}.inf(true)))
	posInf := math.Float32frombits(uint32(binary32{}.inf(false)))

	tests := []test{
		{"zero add zero", 0, 0, 0x00},
		{"zero add -zero", 0, negZ, 0x00},
		{"-zero add zero", negZ, 0, 0x00},
		{"-zero add -zero", negZ, negZ, 0x80},
		{"zero add one", 0, 1, 0x38},
		{"one add zero", 1, 0, 0x38},
		{"-zero add one", negZ, 1, 0x38},
		{"one add -zero", 1, negZ, 0x38},
		{"zero add -one", 0, -1, 0xb8},
		{"-one add zero", -1, 0, 0xb8},
		{"-zero add -one", negZ, -1, 0xb8},
		{"-one add -zero", -1, negZ, 0xb8},
		{"tau", math.Pi, math.Pi, 0x4d},
		{"one add -one", 1, -1, 0x0000},
		{"two add -two", 2, -2, 0x0000},
		{"tiny add -almost(tiny)", 0x1p-5, -0x1.ep-6, 0x01},
		{"nextDown(inf) add epsilon", 0x1.ep7, 0x1p3, 0x78}, // round towards even
		{"big add big", 0x1p6, 0x1p6, 0x70},
		{"big.8 add big.8", 0x1.8p6, 0x1.8p6, 0x74}, // 0b0_1110_100
		{"nextDown(inf) add nexDown(inf)", 0x1.ep7, 0x1.ep7, 0x78}, // overflow to inf
		{"+inf add +inf", posInf, posInf, 0x78},
		{"-inf add -inf", negInf, negInf, 0xf8},
		{"+inf add -inf", posInf, negInf, 0x7c},
		{"-inf add +inf", negInf, posInf, 0x7c},
		{"+inf add 0", posInf, 0, 0x78},
		{"-inf add 0", negInf, 0, 0xf8},
		{"+inf add -0", posInf, negZ, 0x78},
		{"-inf add -0", negInf, negZ, 0xf8},
		{"0 add +inf", 0, posInf, 0x78},
		{"0 add -inf", 0, negInf, 0xf8},
		{"-0 add +inf", negZ, posInf, 0x78},
		{"-0 add -inf", negZ, negInf, 0xf8},
		{"2.25 add -2.25", 2.25, -2.25, 0x0000},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			f, g := Float8p4FromFloat(tt.x), Float8p4FromFloat(tt.y)

			// f = f.NextDown().NextUp()

			t.Logf("x: %04x: %#v", f, f)
			t.Logf("y: %04x: %#v", g, g)

			res := f.Add(g)

			t.Logf("r: %04x: %#v", res, res)

			if bits := res.Bits(); uint16(bits) != tt.bits {
				t.Errorf("Float8p4(%x) + Float8p4(%x) = %04x, but expected %04x", tt.x, tt.y, bits, tt.bits)
			}
		})
	}
}

func TestFloat8p4OpMul(t *testing.T) {
	type test struct {
		name string
		x, y float32
		bits uint16
	}

	negZ := math.Float32frombits(1 << 31)
	negInf := float32(math.Inf(-1))
	posInf := float32(math.Inf(1))

	tests := []test{
		{"zero mul zero", 0, 0, 0x00},
		{"zero mul -zero", 0, negZ, 0x80},
		{"-zero mul zero", negZ, 0, 0x80},
		{"-zero mul -zero", negZ, negZ, 0x00},
		{"zero mul one", 0, 1, 0x00},
		{"one mul zero", 1, 0, 0x00},
		{"-zero mul one", negZ, 1, 0x80},
		{"one mul -zero", 1, negZ, 0x80},
		{"zero mul -one", 0, -1, 0x80},
		{"-one mul zero", -1, 0, 0x80},
		{"-zero mul -one", negZ, -1, 0x00},
		{"-one mul -zero", -1, negZ, 0x00},
		{"e_squared", math.E, math.E, 0x4f},
		{"pi_squared", math.Pi, math.Pi, 0x53},
		{"phi_square", math.Phi, math.Phi, 0x43},
		{"one mul -one", 1, -1, 0xb8},
		{"two mul -two", 2, -2, 0xc8},
		{"tiny mul -almost(tiny)", 0x1p-5, -0x1.ep-6, 0x80},
		{"nextDown(inf) mul 1", 0x1.ep7, 1, 0x77},
		{"nextDown(inf) mul 1+epsilon_10_001", 0x1.ep7, 0x1.11p0, 0x78}, // round towards even
		{"nextDown(inf) mul nextDown(inf)", 0x1.ep7, 0x1.ep7, 0x78},     // test maximum overflow
		{"+inf mul +inf", posInf, posInf, 0x78},
		{"-inf mul -inf", negInf, negInf, 0x78},
		{"+inf mul -inf", posInf, negInf, 0xf8},
		{"-inf mul +inf", negInf, posInf, 0xf8},
		{"+inf mul 0", posInf, 0, 0x7c},
		{"-inf mul 0", negInf, 0, 0x7c},
		{"+inf mul -0", posInf, negZ, 0x7c},
		{"-inf mul -0", negInf, negZ, 0x7c},
		{"0 mul +inf", 0, posInf, 0x7c},
		{"0 mul -inf", 0, negInf, 0x7c},
		{"-0 mul +inf", negZ, posInf, 0x7c},
		{"-0 mul -inf", negZ, negInf, 0x7c},
		{"1+1/2 mul -1-1/2", 0x1.8p0, -0x1.8p0, 0xc1}, // fraction remains
		{"1+1/4 mul -1-1/4", 0x1.4p0, -0x1.4p0, 0xbc}, // fraction remains
		{"1+1/8 mul -1-1/8", 0x1.2p0, -0x1.2p0, 0xba}, // fraction remains
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			f, g := Float8p4FromFloat(tt.x), Float8p4FromFloat(tt.y)

			t.Logf("x: %x: %#v", f, f)
			t.Logf("y: %x: %#v", g, g)

			r32 := f.Float32() * g.Float32()
			t.Logf("r32: %.7f, %#v", r32, Float8p4FromFloat(r32))

			res := f.Mul(g)
			bits := res.Bits()

			t.Logf("  r: %.7f: %#v", res, res)

			if uint16(bits) != tt.bits {
				t.Errorf("Float8p4(%x) × Float8p4(%x) = %04x, but expected %04x", tt.x, tt.y, bits, tt.bits)
			}
		})
	}
}

func TestFloat8p4OpMAdd(t *testing.T) {
	type test struct {
		name string
		x, y, z float32
		bits uint16
	}

	negZ := math.Float32frombits(1 << 31)
	negInf := float32(math.Inf(-1))
	posInf := float32(math.Inf(1))

	_, _, _ = negZ, negInf, posInf

	tests := []test{
		{"zero mul zero add zero", 0, 0, 0, 0x0000},
		{"1.555p0_squared - unrounded", 0x1.555p0, 0x1.555p0, -0x1.c6cp0, 0x1072 },
		{"1.555p0_squared - rounded", 0x1.555p0, 0x1.555p0, -0x1.c70p0, 0x8f1c },
		{"1.fffcp_squared - unrounded", 0x1.ffcp0, 0x1.ffcp0, -0x1.ff8p1, 0x0010 },
		{"e mul e add -e squared", math.E, math.E, -0x1.d90p2, 0x1400},
		{"pi mul pi add -pi squared", math.Pi, math.Pi, -0x1.3bcp3, 0x9b80},
		{"φ mul φ add -φ squared", math.Phi, math.Phi, -0x1.4f4p1, 0x919e},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			f, g, h := Float8p4FromFloat(tt.x), Float8p4FromFloat(tt.y), Float8p4FromFloat(tt.z)

			t.Logf("x: %+x: %#v", f, f)
			t.Logf("y: %+x: %#v", g, g)
			t.Logf("z: %+x: %#v", h, h)

			r32 := f.Float32() * g.Float32() + h.Float32()
			t.Logf("r32: %+.7x, %#v", r32, Float8p4FromFloat(r32))

			xy := f.Mul(g)
			t.Logf(" xy: %+.7x: %#v", xy, xy)
			rnd := xy.Add(h)
			t.Logf("rnd: %+.7x: %#v", rnd, rnd) // round between

			res := FMA(f, g, h)
			bits := res.Bits()

			t.Logf("  r: %+.7x: %#v", res, res)

			if uint16(bits) != tt.bits {
				t.Errorf("F16(%x) × F16(%x) + F16(%x) = %04x, but expected %04x", tt.x, tt.y, tt.z, bits, tt.bits)
			}
		})
	}
}

func TestFloat8p4OpDiv(t *testing.T) {
	type test struct {
		name string
		x, y float32
		bits uint16
	}

	negZ := math.Float32frombits(1 << 31)
	negInf := float32(math.Inf(-1))
	posInf := float32(math.Inf(1))

	_, _, _ = negZ, negInf, posInf

	tests := []test{
		{"zero div zero", 0, 0, 0x7e00},
		{"zero div -zero", 0, negZ, 0x7e00},
		{"-zero div zero", negZ, 0, 0x7e00},
		{"-zero div -zero", negZ, negZ, 0x7e00},
		{"zero div one", 0, 1, 0x0000},
		{"one div zero", 1, 0, 0x7c00},
		{"-zero div one", negZ, 1, 0x8000},
		{"one div -zero", 1, negZ, 0xfc00},
		{"zero div -one", 0, -1, 0x8000},
		{"-one div zero", -1, 0, 0xfc00},
		{"-zero div -one", negZ, -1, 0x0000},
		{"-one div -zero", -1, negZ, 0x7c00},
		{"pi div pi", math.Pi, math.Pi, 0x3c00},
		{"one div -one", 1, -1, 0xbc00},
		{"two div -two", 2, -2, 0xbc00},
		{"tiny div -almost(tiny)", 0x1p-14, -0x1.ff8p-15, 0xbc01},
		{"nextDown(inf) div 1", 0x1.ffcp15, 1, 0x7bff},
		{"nextDown(inf) div 1-epsilon_10_001", 0x1.ffcp15, 0x0.9978p0, 0x7c00}, // round towards even
		{"+inf div +inf", posInf, posInf, 0x7e00},
		{"-inf div -inf", negInf, negInf, 0x7e00},
		{"+inf div -inf", posInf, negInf, 0x7e00},
		{"-inf div +inf", negInf, posInf, 0x7e00},
		{"+inf div 0", posInf, 0, 0x7c00},
		{"-inf div 0", negInf, 0, 0xfc00},
		{"+inf div -0", posInf, negZ, 0xfc00},
		{"-inf div -0", negInf, negZ, 0x7c00},
		{"0 div +inf", 0, posInf, 0x0000},
		{"0 div -inf", 0, negInf, 0x8000},
		{"-0 div +inf", negZ, posInf, 0x8000},
		{"-0 div -inf", negZ, negInf, 0x0000},
		{"8.125 div -8.125", 8.125, -8.125, 0xbc00}, // fraction falls off
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			f, g := Float8p4FromFloat(tt.x), Float8p4FromFloat(tt.y)

			sf := fmt.Sprintf("%+.4f", f)
			sg := fmt.Sprintf("%+.4f", g)
			l := max(len(sf), len(sg))

			t.Logf("x: %*s: %#v", l, sf, f)
			t.Logf("y: %*s: %#v", l, sg, g)

			r32 := f.Float32() / g.Float32()
			t.Logf("r32: %+.7f, %#v", r32, Float8p4FromFloat(r32))

			res := f.Div(g)
			bits := res.Bits()

			t.Logf("  r: %+.7f: %#v", res, res)

			if uint16(bits) != tt.bits {
				t.Errorf("Float8p4(%x) ÷ Float8p4(%x) = %04x, but expected %04x", tt.x, tt.y, bits, tt.bits)
			}
		})
	}
}


