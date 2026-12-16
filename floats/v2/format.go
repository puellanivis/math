package floats

import (
	"bytes"
	"fmt"
	"io"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/puellanivis/math/bits/v2"
)

func goString[SPEC spec[D], D bits.Uint[D]](spec SPEC, x D) string {
	sz := 2 // 0b

	var sw int
	ew, mw := spec.expWidth(), spec.mantWidth()

	if !spec.signMask().IsZero() {
		sw++

		sz += sw

		if ew != 0 || mw != 0 {
			sz++
		}
	}

	if ew != 0 && mw != 0 {
		sz++
	}

	sz += ew + mw

	b := bytes.Repeat([]byte{'0'}, sz)
	b[1] = 'b'

	sign, mag := signMag(spec, x)
	if sign {
		b[2] = '1'
	}

	e, m := decomp(spec, mag)

	if sw != 0 && (ew != 0 || mw != 0) {
		b[2+sw] = '_'
		sw++
	}
	e.Append(b[2+sw+(ew-bits.Len(e)):][:0], 2)

	if ew != 0 && mw != 0 {
		b[2+sw+ew] = '_'
		ew++
	}
	m.Append(b[2+sw+ew+(mw-bits.Len(m)):][:0], 2)

	return string(b)
}

func moreFormat(s string, f fmt.State, verb rune) {
	var width int
	if w, ok := f.Width(); ok {
		width = w
	}

	if leftPad := width - len(s); leftPad > 0 {
		switch {
		case f.Flag('0'):
			f.Write(bytes.Repeat([]byte("0"), leftPad))
		default:
			f.Write(bytes.Repeat([]byte(" "), leftPad))
		}
	}

	io.WriteString(f, s)

	if rightPad := -width - len(s); rightPad > 0 {
		f.Write(bytes.Repeat([]byte(" "), rightPad))
	}
}

func specialFormat[SPEC spec[D], D bits.Uint[D]](spec SPEC, sign bool, mag D) string {
	_, inf, nan := classify(spec, mag)
	switch {
	case inf:
		if sign {
			return "-Inf"
		}

		return "+Inf"

	case nan:
		return "NaN"
	}

	return ""
}

func bFormat[SPEC spec[D], D bits.Uint[D]](spec SPEC, x D, f fmt.State) string {
	sign, mag := signMag(spec, x)

	if s := specialFormat(spec, sign, mag); s != "" {
		return s
	}

	sb := new(strings.Builder)

	switch {
	case sign:
		sb.WriteString("-")
	case f.Flag('+'):
		sb.WriteString("+")
	}

	e, m := decomp(spec, mag)

	if !e.IsZero() {
		m = m.Or(bits.Pow2[D](spec.mantWidth()))
	}

	b, _ := m.Append(nil, 10)
	sb.Write(b)

	exp := max(e.Int(), 1) - spec.expBias() - spec.mantWidth()
	fmt.Fprintf(sb, "p%+d", exp)

	return sb.String()
}

func fill[S ~[]E, E any](in S, v E) {
	for i := range in {
		in[i] = v
	}
}

func xFormat[SPEC spec[D], D bits.Uint[D]](spec SPEC, x D, f fmt.State) string {
	sign, mag := signMag(spec, x)

	if s := specialFormat(spec, sign, mag); s != "" {
		return s
	}

	sb := new(strings.Builder)

	switch {
	case sign:
		sb.WriteString("-")
	case f.Flag('+'):
		sb.WriteString("+")
	}

	if mag.IsZero() {
		sb.WriteString("0x0")

		if prec, ok := f.Precision(); ok && prec > 0 {
			sb.WriteByte('.')
			sb.Write(bytes.Repeat([]byte("0"), prec))
		}

		sb.WriteString("p+00")

		return sb.String()
	}

	exp, mant := normExpMant(spec, mag)

	// put the set MSB into the least significant bit of the most-significant nibble.
	mant = mant.Shr(3)

	// format the mantissa as 1xxxxx...
	b, _ := mant.Append(nil, 16)

	// write the MSB and then trim it off the buffer.
	sb.WriteString("0x1")
	b = b[1:]

	if prec, ok := f.Precision(); ok {
		switch {
		case prec > len(b):
			// add more zeros to meet the precision requested.
			b = slices.Grow(b, prec-len(b))
			fill(b[len(b):prec], '0')
			b = b[:prec]

		case prec == -1:
			for b[len(b)-1] == '0' {
				b = b[:len(b)-1]
			}

		case len(b) < prec:
			b = b[:prec] // trim digits to meet precision requested.
		}
	}

	if len(b) > 0 {
		sb.WriteString(".")
		sb.Write(b)
	}

	exp -= spec.expBias()

	if exp < 0 {
		sb.WriteString("p-")
	} else {
		sb.WriteString("p+")
	}

	exp = max(exp, -exp)

	b = strconv.AppendInt(b[:0], int64(exp), 10) // reuse the buffer we used for the mantissa.
	if len(b) < 2 {
		sb.WriteString("0")
	}
	sb.Write(b)

	return sb.String()
}

func format[SPEC spec[D], D bits.Uint[D]](spec SPEC, x D, f fmt.State, verb rune) {
	switch verb {
	case 'b':
		moreFormat(bFormat(spec, x, f), f, verb)

	case 'x', 'X':
		s := xFormat(spec, x, f)
		if verb == 'X' {
			s = strings.ToUpper(s)
		}
		moreFormat(s, f, verb)

	case 'v':
		if f.Flag('#') {
			io.WriteString(f, goString(spec, x))
			return
		}

		fallthrough

	default:
		if spec.width() <= 32 {
			g := math.Float32frombits(uint32(convert[RoundTowardZero, binary32](spec, x).Uint()))
			fmt.Fprintf(f, fmt.FormatString(f, verb), g)
			return
		}

		panic("unimplemented")
	}
}
