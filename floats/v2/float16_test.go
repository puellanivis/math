package floats

import (
	"fmt"
	"math"
	"testing"

	"github.com/puellanivis/math/bits/v2"
)

func Float16FromFloat(f float32) Float16 {
	return Float16{
		datum: convert[RoundTiesToEven, binary16](binary32{}, bits.To[bits.Uint32](math.Float32bits(f))),
	}
}

func TestFloat16Numbers(t *testing.T) {
	type test struct {
		name string
		in   float32
		bits uint16
	}

	tests := []test{
		{"zero", 0, 0},
		{"one", 1, 0x3c00},
		{"two-tiny", 0x1.ffep0, 0x4000}, // rounding required
		{"neg one", -1, 0xbc00},
		{"pi", math.Pi, 0x4248},
		{"1p-12", 0x1p-12, 0x0c00},
		{"1p-13", 0x1p-13, 0x0800},
		{"1p-14", 0x1p-14, 0x0400},
		{"1p-15", 0x1p-15, 0x0200},
		{"1p-16", 0x1p-16, 0x0100},
		{"1p-17", 0x1p-17, 0x0080},
		{"1p-18", 0x1p-18, 0x0040},
		{"1p-19", 0x1p-19, 0x0020},
		{"1p-20", 0x1p-20, 0x0010},
		{"1p-21", 0x1p-21, 0x0008},
		{"1p-22", 0x1p-22, 0x0004},
		{"1p-23", 0x1p-23, 0x0002},
		{"1p-24", 0x1p-24, 0x0001}, // smallest non-zero float16:  0b0_00000_0000000001:00

		// These require at least one guard bit to round correctly.
		{"1.8p-24", 0x1.8p-24, 0x0002}, // half rounds towards even:   0b0_00000_0000000001:10
		{"1p-25", 0x1p-25, 0x0000},     // half rounds towards even:   0b0_00000_0000000000:10
		{"1p-26", 0x1p-26, 0x0000},     // less than half rounds down: 0b0_00000_0000000000:01

		// These require more than one guard bit to round correctly.
		{"1.Cp-24", 0x1.Cp-24, 0x0002}, // greater than half rounds up 0b0_00000_0000000001:11
		{"1.4p-24", 0x1.4p-24, 0x0001}, // less than half rounds down  0b0_00000_0000000001:01
		{"1.8p-25", 0x1.8p-25, 0x0001}, // greater than half rounds up 0b0_00000_0000000000:11

		// There should be just enough easily available guard bits (exponent bits) to correctly round this.
		// 0b0_00000_0000000000:10001
		{"1p-25+guard", 0x1.1p-25, 0x0001},

		// This should be just beyond the limit of easily available guard bits to round correctly.
		// 0b0_00000_0000000000:10000:1
		{"1p-25+guard", 0x1.08p-25, 0x0001},

		// This is the limit of the bits of precision available in a float32 to round correctly.
		// 0b0_00000_0000000000:10000:0000000000000000001
		{"1p-25+ε", 0x1.000002p-25, 0x0001},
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

			f := To[Float16](tt.in)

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
			t.Logf("bits:\n%#04x\n%#04x", f.bits(), tt.bits)

			if bits != tt.bits {
				t.Errorf("Float16FromFloat(%x) = %04x, but expected %04x", tt.in, bits, tt.bits)
			}
		})
	}
}

func TestFloat16OpAdd(t *testing.T) {
	type test struct {
		name string
		x, y float32
		bits uint16
	}

	negZ := math.Float32frombits(1 << 31)
	negInf := math.Float32frombits(uint32(binary32{}.inf(true)))
	posInf := math.Float32frombits(uint32(binary32{}.inf(false)))

	tests := []test{
		{"zero add zero", 0, 0, 0x0000},
		{"zero add -zero", 0, negZ, 0x0000},
		{"-zero add zero", negZ, 0, 0x0000},
		{"-zero add -zero", negZ, negZ, 0x8000},
		{"zero add one", 0, 1, 0x3c00},
		{"one add zero", 1, 0, 0x3c00},
		{"-zero add one", negZ, 1, 0x3c00},
		{"one add -zero", 1, negZ, 0x3c00},
		{"zero add -one", 0, -1, 0xbc00},
		{"-one add zero", -1, 0, 0xbc00},
		{"-zero add -one", negZ, -1, 0xbc00},
		{"-one add -zero", -1, negZ, 0xbc00},
		{"tau", math.Pi, math.Pi, 0x4648},
		{"one add -one", 1, -1, 0x0000},
		{"two add -two", 2, -2, 0x0000},
		{"tiny add -almost(tiny)", 0x1p-14, -0x1.ff8p-15, 0x0001},
		{"nextDown(inf) add epsilon", 0x1.ffcp15, 0x1p4, 0x7c00}, // round towards even
		{"big add big", 0x1p14, 0x1p14, 0x7800},
		{"big.8 add big.8", 0x1.8p14, 0x1.8p14, 0x7a00},                    // 0b0_11110_1000000000
		{"nextDown(inf) add nexDown(inf)", 0x1.ffcp15, 0x1.ffcp15, 0x7c00}, // overflow to inf
		{"+inf add +inf", posInf, posInf, 0x7c00},
		{"-inf add -inf", negInf, negInf, 0xfc00},
		{"+inf add -inf", posInf, negInf, 0x7e00},
		{"-inf add +inf", negInf, posInf, 0x7e00},
		{"+inf add 0", posInf, 0, 0x7c00},
		{"-inf add 0", negInf, 0, 0xfc00},
		{"+inf add -0", posInf, negZ, 0x7c00},
		{"-inf add -0", negInf, negZ, 0xfc00},
		{"0 add +inf", 0, posInf, 0x7c00},
		{"0 add -inf", 0, negInf, 0xfc00},
		{"-0 add +inf", negZ, posInf, 0x7c00},
		{"-0 add -inf", negZ, negInf, 0xfc00},
		{"8.125 add -8.125", 8.125, -8.125, 0x0000},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			f, g := Float16FromFloat(tt.x), Float16FromFloat(tt.y)

			// f = f.NextDown().NextUp()

			t.Logf("x: %04x: %#v", f, f)
			t.Logf("y: %04x: %#v", g, g)

			res := f.Add(g)

			t.Logf("r: %04x: %#v", res, res)

			if bits := res.Bits(); bits != tt.bits {
				t.Errorf("Float16(%x) + Float16(%x) = %04x, but expected %04x", tt.x, tt.y, bits, tt.bits)
			}
		})
	}
}

func TestFloat16OpMul(t *testing.T) {
	type test struct {
		name string
		x, y float32
		bits uint16
	}

	negZ := math.Float32frombits(1 << 31)
	negInf := float32(math.Inf(-1))
	posInf := float32(math.Inf(1))

	tests := []test{
		{"zero mul zero", 0, 0, 0x0000},
		{"zero mul -zero", 0, negZ, 0x8000},
		{"-zero mul zero", negZ, 0, 0x8000},
		{"-zero mul -zero", negZ, negZ, 0x0000},
		{"zero mul one", 0, 1, 0x0000},
		{"one mul zero", 1, 0, 0x0000},
		{"-zero mul one", negZ, 1, 0x8000},
		{"one mul -zero", 1, negZ, 0x8000},
		{"zero mul -one", 0, -1, 0x8000},
		{"-one mul zero", -1, 0, 0x8000},
		{"-zero mul -one", negZ, -1, 0x0000},
		{"-one mul -zero", -1, negZ, 0x0000},
		{"e_squared", math.E, math.E, 0x4764},
		{"pi_squared", math.Pi, math.Pi, 0x48ef},
		{"phi_square", math.Phi, math.Phi, 0x413d},
		{"one mul -one", 1, -1, 0xbc00},
		{"two mul -two", 2, -2, 0xc400},
		{"tiny mul -almost(tiny)", 0x1p-14, -0x1.ff8p-15, 0x8000},
		{"nextDown(inf) mul 1", 0x1.ffcp15, 1, 0x7bff},
		{"nextDown(inf) mul 1+epsilon_10_001", 0x1.ffcp15, 0x1.0022p0, 0x7c00}, // round towards even
		{"nextDown(inf) mul nextDown(inf)", 0x1.ffcp15, 0x1.ffcp15, 0x7c00},    // test maximum overflow
		{"+inf mul +inf", posInf, posInf, 0x7c00},
		{"-inf mul -inf", negInf, negInf, 0x7c00},
		{"+inf mul -inf", posInf, negInf, 0xfc00},
		{"-inf mul +inf", negInf, posInf, 0xfc00},
		{"+inf mul 0", posInf, 0, 0x7e00},
		{"-inf mul 0", negInf, 0, 0x7e00},
		{"+inf mul -0", posInf, negZ, 0x7e00},
		{"-inf mul -0", negInf, negZ, 0x7e00},
		{"0 mul +inf", 0, posInf, 0x7e00},
		{"0 mul -inf", 0, negInf, 0x7e00},
		{"-0 mul +inf", negZ, posInf, 0x7e00},
		{"-0 mul -inf", negZ, negInf, 0x7e00},
		{"8+1/128 mul -8-1/128", 0x1.004p3, -0x1.004p3, 0xd402}, // fraction remains
		{"8+1/256 mul -8-1/256", 0x1.002p3, -0x1.002p3, 0xd400}, // fraction falls off
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			f, g := Float16FromFloat(tt.x), Float16FromFloat(tt.y)

			t.Logf("x: %x: %#v", f, f)
			t.Logf("y: %x: %#v", g, g)

			r32 := f.Float32() * g.Float32()
			t.Logf("r32: %.7f, %#v", r32, Float16FromFloat(r32))

			res := f.Mul(g)
			bits := res.Bits()

			t.Logf("  r: %.7f: %#v", res, res)

			if bits != tt.bits {
				t.Errorf("Float16(%x) × Float16(%x) = %04x, but expected %04x", tt.x, tt.y, bits, tt.bits)
			}
		})
	}
}

func TestFloat16OpMAdd(t *testing.T) {
	type test struct {
		name    string
		x, y, z float32
		bits    uint16
	}

	negZ := math.Float32frombits(1 << 31)
	negInf := float32(math.Inf(-1))
	posInf := float32(math.Inf(1))

	_, _, _ = negZ, negInf, posInf

	tests := []test{
		{"zero mul zero add zero", 0, 0, 0, 0x0000},
		{"1.555p0_squared - unrounded", 0x1.555p0, 0x1.555p0, -0x1.c6cp0, 0x1072},
		{"1.555p0_squared - rounded", 0x1.555p0, 0x1.555p0, -0x1.c70p0, 0x8f1c},
		{"1.fffcp_squared - unrounded", 0x1.ffcp0, 0x1.ffcp0, -0x1.ff8p1, 0x0010},
		{"e mul e add -e squared", math.E, math.E, -0x1.d90p2, 0x1400},
		{"pi mul pi add -pi squared", math.Pi, math.Pi, -0x1.3bcp3, 0x9b80},
		{"φ mul φ add -φ squared", math.Phi, math.Phi, -0x1.4f4p1, 0x919e},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			f, g, h := Float16FromFloat(tt.x), Float16FromFloat(tt.y), Float16FromFloat(tt.z)

			t.Logf("x: %+x: %#v", f, f)
			t.Logf("y: %+x: %#v", g, g)
			t.Logf("z: %+x: %#v", h, h)

			r32 := f.Float32()*g.Float32() + h.Float32()
			t.Logf("r32: %+.7x, %#v", r32, Float16FromFloat(r32))

			xy := f.Mul(g)
			t.Logf(" xy: %+.7x: %#v", xy, xy)
			rnd := xy.Add(h)
			t.Logf("rnd: %+.7x: %#v", rnd, rnd) // round between

			res := FMA(f, g, h)
			bits := res.Bits()

			t.Logf("  r: %+.7x: %#v", res, res)

			if bits != tt.bits {
				t.Errorf("F16(%x) × F16(%x) + F16(%x) = %04x, but expected %04x", tt.x, tt.y, tt.z, bits, tt.bits)
			}
		})
	}
}

func TestFloat16OpDiv(t *testing.T) {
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
			f, g := Float16FromFloat(tt.x), Float16FromFloat(tt.y)

			sf := fmt.Sprintf("%+.4f", f)
			sg := fmt.Sprintf("%+.4f", g)
			l := max(len(sf), len(sg))

			t.Logf("x: %*s: %#v", l, sf, f)
			t.Logf("y: %*s: %#v", l, sg, g)

			r32 := f.Float32() / g.Float32()
			t.Logf("r32: %+.7f, %#v", r32, Float16FromFloat(r32))

			res := f.Div(g)
			bits := res.Bits()

			t.Logf("  r: %+.7f: %#v", res, res)

			if bits != tt.bits {
				t.Errorf("Float16(%x) ÷ Float16(%x) = %04x, but expected %04x", tt.x, tt.y, bits, tt.bits)
			}
		})
	}
}
