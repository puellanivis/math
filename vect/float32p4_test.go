package vect

import (
	"math"
	"math/rand/v2"
	"testing"
)

func randVect() Float32p4 {
	return Float32p4{
		W: rand.Float32(),
		X: rand.Float32(),
		Y: rand.Float32(),
		Z: rand.Float32(),
	}
}

func TestAdd(t *testing.T) {
	var v128 V128

	for range 65536 {
		v, u := randVect(), randVect()

		want := Float32p4{
			W: v.W + u.W,
			X: v.X + u.X,
			Y: v.Y + u.Y,
			Z: v.Z + u.Z,
		}

		v128.StorePS(0, v)
		v128.StorePS(1, u)
		v128.AddPS(0, 0, 1)

		if got := v128.LoadPS(0); got != want {
			t.Fatalf("Add() =\n\t got: %g\n\twant: %g", got, want)
		}
	}
}

func TestSplatS(t *testing.T) {
	var v128 V128

	for range 65536 {
		f := rand.Float32()

		want := Float32p4{
			W: f,
			X: f,
			Y: f,
			Z: f,
		}

		v128.SplatPS(0, f)

		if got := v128.LoadPS(0); got != want {
			t.Fatalf("SplatI(%g) =\n\t got: %g\n\twant: %g", f, got, want)
		}
	}
}

func boolToUint32(cond bool) uint32 {
	if cond {
		return ^uint32(0)
	}

	return 0
}

func TestCmpLt(t *testing.T) {
	var v128 V128

	for range 65536 {
		v, u := randVect(), randVect()

		want := Uint32p4{
			W: boolToUint32(v.W < u.W),
			X: boolToUint32(v.X < u.X),
			Y: boolToUint32(v.Y < u.Y),
			Z: boolToUint32(v.Z < u.Z),
		}

		v128.StorePS(0, v)
		v128.StorePS(1, u)
		v128.CmpLtPS(0, 0, 1)

		if got := v128.LoadUint32p4(0); got != want {
			t.Fatalf("CmpLt() =\n\t got: %x\n\twant: %x", got, want)
		}
	}
}

func TestHAdd(t *testing.T) {
	var v128 V128

	for range 65536 {
		v := randVect()

		// Order of additions is important here! Floats are not strictly associative.
		f := (v.W + v.X) + (v.Y + v.Z)

		want := Float32p4{ f, f, f, f }.bits()

		v128.StorePS(0, v)
		v128.HAddPS(0, 0)

		if got := v128.LoadUint32p4(0); got != want {
			t.Fatalf("HAdd() =\n\t got: %x\n\twant: %x", got, want)
		}
	}
}

func TestHSub(t *testing.T) {
	var v128 V128

	for range 65536 {
		v := randVect()

		// Order of additions is important here! Floats are not strictly associative.
		f := (v.W - v.X) - (v.Y + v.Z)

		want := Float32p4{ f, f, f, f }.bits()

		v128.StorePS(0, v)
		v128.HSubPS(0, 0)

		if got := v128.LoadUint32p4(0); got != want {
			t.Fatalf("HSub() =\n\t got: %x\n\twant: %x", got, want)
		}
	}
}

func TestDot(t *testing.T) {
	var v128 V128

	for range 65536 {
		v, u := randVect(), randVect()

		// Order of additions is important here! Floats are not strictly associative.
		f := v.X*u.X + (v.Y*u.Y + v.Z*u.Z)

		want := Float32p4{ f, 0, 0, 0 }.bits()

		v128.StorePS(0, v)
		v128.StorePS(1, u)
		v128.DotPS(0, 0, 1)

		if got := v128.LoadUint32p4(0); got != want {
			t.Fatalf("Dot() =\n\t got: %x\n\twant: %x", got, want)
		}
	}
}

func TestLen(t *testing.T) {
	var v128 V128

	for range 65536 {
		v := randVect()

		// Order of additions is important here! Floats are not strictly associative.
		f := float32(math.Sqrt(float64(v.X*v.X + (v.Y*v.Y + v.Z*v.Z))))

		want := Float32p4{ f, 0, 0, 0 }.bits()

		v128.StorePS(0, v)
		v128.LenPS(0, 0)

		if got := v128.LoadUint32p4(0); got != want {
			t.Fatalf("Len() =\n\t got: %x\n\twant: %x", got, want)
		}
	}
}

func TestNormalize(t *testing.T) {
	var v128 V128

	for range 65536 {
		v := randVect()

		// Order of additions is important here! Floats are not strictly associative.
		f := float32(math.Sqrt(float64(v.X*v.X + (v.Y*v.Y + v.Z*v.Z))))

		want := Float32p4{
 			W: v.W / f,
			X: v.X / f,
			Y: v.Y / f,
			Z: v.Z / f,
		}.bits()

		v128.StorePS(0, v)
		v128.NormalizePS(0, 0)

		if got := v128.LoadUint32p4(0); got != want {
			t.Fatalf("Normalize() =\n\t got: %x\n\twant: %x", got, want)
		}
	}
}

func TestCross(t *testing.T) {
	var v128 V128

	for range 65536 {
		v, u := randVect(), randVect()

		want := Float32p4{
			W: 0,
			X: v.Y * u.Z - v.Z * u.Y,
			Y: v.Z * u.X - v.X * u.Z,
			Z: v.X * u.Y - v.Y * u.X,
		}

		v128.StorePS(0, v)
		v128.StorePS(1, u)
		v128.CrossPS(0, 0, 1)

		if got := v128.LoadPS(0); got != want {
			t.Fatalf("Cross() =\n\t got: %g\n\twant: %g", got, want)
		}
	}
}

func TestQMul(t *testing.T) {
	var v128 V128

	type test struct {
		v, u, want Float32p4
	}

	u := Float32p4{ 1, 0, 0, 0 }
	i := Float32p4{ 0, 1, 0, 0 }
	j := Float32p4{ 0, 0, 1, 0 }
	k := Float32p4{ 0, 0, 0, 1 }
	nu := Float32p4{-1, 0, 0, 0 }
	ni := Float32p4{0, -1, 0, 0 }
	nj := Float32p4{0, 0, -1, 0 }
	nk := Float32p4{0, 0, 0, -1 }
	

	tests := []test{
		test{ Float32p4{ 0, 0, 0, 0 }, Float32p4{ 0, 0, 0, 0 }, Float32p4{ +0, +0, +0, +0 } },
		test{ u, u, u },
		test{ i, u, i },
		test{ j, u, j },
		test{ k, u, k },

		test{ i, i, nu },
		test{ u, i, i },
		test{ k, i, j },
		test{ j, i, nk },

		test{ j, j, nu },
		test{ k, j, ni },
		test{ u, j, j },
		test{ i, j, k },

		test{ k, k, nu },
		test{ j, k, i },
		test{ i, k, nj },
		test{ u, k, k },
	}

	for i, tt := range tests {
		v128.StorePS(0, tt.v)
		v128.StorePS(1, tt.u)
		v128.QMulPS(0, 0, 1)

		if got := v128.LoadPS(0); got != tt.want {
			t.Fatalf("QMul(test[%d]) =\n\t got: %g\n\twant: %g", i, got, tt.want)
		}
	}

	for range 65536 {
		v, u := randVect(), randVect()

		want := Float32p4{
			W: (v.W*u.W - v.X*u.X) + (-v.Y*u.Y - v.Z*u.Z),
			X: (v.X*u.W + v.W*u.X) + (-v.Z*u.Y + v.Y*u.Z),
			Y: (v.Y*u.W + v.Z*u.X) + (+v.W*u.Y - v.X*u.Z),
			Z: (v.Z*u.W - v.Y*u.X) + (+v.X*u.Y + v.W*u.Z),
		}

		v128.StorePS(0, v)
		v128.StorePS(1, u)
		v128.QMulPS(0, 0, 1)

		if got := v128.LoadPS(0); got != want {
			t.Fatalf("QMul() =\n\t got: %g\n\twant: %g", got, want)
		}
	}
}

func TestQDiv(t *testing.T) {
	var v128 V128

	type test struct {
		v, u, want Float32p4
	}

	u := Float32p4{ 1, 0, 0, 0 }
	i := Float32p4{ 0, 1, 0, 0 }
	j := Float32p4{ 0, 0, 1, 0 }
	k := Float32p4{ 0, 0, 0, 1 }
	ni := Float32p4{0, -1, 0, 0 }
	nj := Float32p4{0, 0, -1, 0 }
	nk := Float32p4{0, 0, 0, -1 }
	

	tests := []test{
		test{ u, u, u },
		test{ i, u, i },
		test{ j, u, j },
		test{ k, u, k },

		test{ u, i, ni },
		test{ i, i, u },
		test{ j, i, nk },
		test{ k, i, j },

		test{ u, j, nj },
		test{ i, j, k },
		test{ j, j, u },
		test{ k, j, ni },

		test{ u, k, nk },
		test{ i, k, nj },
		test{ j, k, i },
		test{ k, k, u },
	}

	for i, tt := range tests {
		v128.StorePS(0, tt.v)
		v128.StorePS(1, tt.u)
		v128.QDivPS(0, 0, 1)

		if got := v128.LoadPS(0); got != tt.want {
			t.Fatalf("QDiv(test[%d]) =\n\t got: %g\n\twant: %g", i, got, tt.want)
		}
	}

	for range 65536 {
		v, u := randVect(), randVect()

		u2 := (u.W*u.W + u.X*u.X) + (u.Y*u.Y + u.Z*u.Z)

		want := Float32p4{
			W: ((v.W*u.W + v.X*u.X) + (+v.Y*u.Y + v.Z*u.Z)) / u2,
			X: ((v.X*u.W - v.W*u.X) + (-v.Z*u.Y + v.Y*u.Z)) / u2,
			Y: ((v.Y*u.W + v.Z*u.X) + (-v.W*u.Y - v.X*u.Z)) / u2,
			Z: ((v.Z*u.W - v.Y*u.X) + (+v.X*u.Y - v.W*u.Z)) / u2,
		}

		v128.StorePS(0, v)
		v128.StorePS(1, u)
		v128.QDivPS(0, 0, 1)

		if got := v128.LoadPS(0); got != want {
			t.Fatalf("QDiv() =\n\t got: %g\n\twant: %g", got, want)
		}
	}
}

func BenchmarkZero(b *testing.B) {
	var v128 V128

	want := Float32p4{}

	_ = want

	b.ResetTimer()
	for range b.N {
		for range 1000 {
			v128.ZeroPS(0)

			/* if got := v128.LoadPS(0); got != want {
				b.Fatalf("ZeroPS() =\n\t got: %g\n\twant: %g", got, want)
			} //*/
		}
	}
}

func BenchmarkMove(b *testing.B) {
	var v128 V128

	v := randVect()

	want := Float32p4{
		W: v.W,
		X: v.X,
		Y: v.Y,
		Z: v.Z,
	}

	_ = want

	v128.StorePS(0, v)

	b.ResetTimer()
	for range b.N {
		for range 1000 {
			//v128.ZeroPS(1)
			v128.MovePS(1, 0)

			/* if got := v128.LoadPS(1); got != want {
				b.Fatalf("MovePS() =\n\t got: %g\n\twant: %g", got, want)
			} //*/
		}
	}
}

func BenchmarkAdd(b *testing.B) {
	var v128 V128

	v, u := randVect(), randVect()

	want := Float32p4{
		W: v.W + u.W,
		X: v.X + u.X,
		Y: v.Y + u.Y,
		Z: v.Z + u.Z,
	}

	_ = want

	v128.StorePS(0, v)
	v128.StorePS(1, u)

	b.ResetTimer()
	for range b.N {
		for range 1000 {
			//v128.ZeroPS(2)
			v128.AddPS(2, 0, 1)

			/* if got := v128.LoadPS(2); got != want {
				b.Fatalf("AddPS() =\n\t got: %g\n\twant: %g", got, want)
			} //*/
		}
	}
}

func BenchmarkQMul(b *testing.B) {
	var v128 V128

	v, u := randVect(), randVect()

	want := Float32p4{
		W: (v.W*u.W - v.X*u.X) + (-v.Y*u.Y - v.Z*u.Z),
		X: (v.X*u.W + v.W*u.X) + (-v.Z*u.Y + v.Y*u.Z),
		Y: (v.Y*u.W + v.Z*u.X) + (+v.W*u.Y - v.X*u.Z),
		Z: (v.Z*u.W - v.Y*u.X) + (+v.X*u.Y + v.W*u.Z),
	}

	_ = want

	v128.StorePS(0, v)
	v128.StorePS(1, u)

	b.ResetTimer()
	for range b.N {
		for range 1000 {
			//v128.ZeroPS(2)
			v128.QMulPS(2, 0, 1)

			/* if got := v128.LoadPS(2); got != want {
				b.Fatalf("QMulPS() =\n\t got: %g\n\twant: %g", got, want)
			} //*/
		}
	}
}

func BenchmarkQDiv(b *testing.B) {
	var v128 V128

	v, u := randVect(), randVect()

	u2 := (u.W*u.W + u.X*u.X) + (u.Y+u.Y + u.Z*u.Z)

	want := Float32p4{
		W: ((v.W*u.W - v.X*u.X) + (-v.Y*u.Y - v.Z*u.Z))/u2,
		X: ((v.X*u.W + v.W*u.X) + (-v.Z*u.Y + v.Y*u.Z))/u2,
		Y: ((v.Y*u.W + v.Z*u.X) + (+v.W*u.Y - v.X*u.Z))/u2,
		Z: ((v.Z*u.W - v.Y*u.X) + (+v.X*u.Y + v.W*u.Z))/u2,
	}

	_ = want

	v128.StorePS(0, v)
	v128.StorePS(1, u)

	b.ResetTimer()
	for range b.N {
		for range 1000 {
			//v128.ZeroPS(2)
			v128.QDivPS(2, 0, 1)

			/* if got := v128.LoadPS(2); got != want {
				b.Fatalf("QDivPS() =\n\t got: %g\n\twant: %g", got, want)
			} //*/
		}
	}
}
