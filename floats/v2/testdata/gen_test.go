package testdata

import (
	"flag"
	"testing"
)

var gen = flag.Bool("gen", false, "generate testdata files")

func TestMain(m *testing.M) {
	flag.Parse()

	if *gen {
		GenerateConvert()
		GenerateFadd()
	}

	m.Run()
}

func TestEncodings(t *testing.T) {
	for u := range 1<<16 {
		u := uint16(u)
		f := toFloat32(u)
		v := toFloat16(f)

		if u != v {
			t.Errorf("toFloat16(toFloat32(%04x)) = %04x", u, v)
		}
	}
}
