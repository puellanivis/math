package floats

import (
	"fmt"

	"github.com/puellanivis/math/bits/v2"
)

var _ = fmt.Println

// RoundingMode defines a rounding mode.
type RoundingMode interface {
	finiteOverflow(sign bool) bool
}

func applyRounding[SPEC spec[D], D bits.Uint[D]](mode RoundingMode, spec SPEC, sign bool, mant, datum D) D {
	guard := spec.guard(mant)

	if guard.IsZero() {
		return datum
	}

	switch mode.(type) {
	case RoundTowardZero:
		return datum

	case RoundTowardPositive:
		return fnextUp(spec, datum)

	case RoundTowardNegative:
		return fnextDown(spec, datum)

	case RoundTiesToAway:
		if guard.Less(spec.guardHalf()) {
			return datum
		}

		return datum.Inc(1)

	case RoundTiesToEven:
		switch guard.Cmp(spec.guardHalf()) {
		case -1:
			return datum
		case 1:
			return datum.Inc(1)
		}

		if datum.Test(bits.To[D](1)) {
			return datum.Inc(1)
		}

		return datum

	case RoundTiesToOdd:
		switch guard.Cmp(spec.guardHalf()) {
		case -1:
			return datum
		case 1:
			return datum.Inc(1)
		}

		if !datum.Test(bits.To[D](1)) {
			return datum.Inc(1)
		}

		return datum

	default:
		panic(fmt.Sprintf("unsupported rounding mode: %T", mode))
	}
}

// RoundTowardZero rounds infinitely precise results to the floating-point numbers
// closest to and no greater in magnitude than the infinitely precise result.
//
// IEEE-754 roundTowardZero
type RoundTowardZero struct{}

func (RoundTowardZero) finiteOverflow(_ bool) bool {
	return true
}

// RoundTowardPositive rounds infinitely precise results to the floating-point numbers
// (possibly +∞) closest to and no lesser than the infinitely precise result.
//
// IEEE-754 roundTowardPositive
type RoundTowardPositive struct{}

func (RoundTowardPositive) finiteOverflow(sign bool) bool {
	return sign
}

// RoundTowardNegative rounds infinitely precise results to the floating-point numbers
// (possibly -∞) closest to and no greater than the infinitely precise result.
//
// IEEE-754 roundTowardNegative
type RoundTowardNegative struct{}

func (RoundTowardNegative) finiteOverflow(sign bool) bool {
	return !sign
}

// RoundTiesToAway rounds infinitely precise results to the floating-point numbers
// (possibly ±∞) nearest to the infinitely precise result;
// if the two nearest floating-point numbers bracketing an unrepresentable infinitely precise result are equally near,
// it will return the one with larger magnitude.
//
// IEEE-754 roundTiesToAway
type RoundTiesToAway struct{}

func (RoundTiesToAway) finiteOverflow(_ bool) bool {
	return false
}

// RoundTiesToEven rounds infinitely precise results to the floating-point numbers
// (possibly ±∞) nearest to the infinitely precise result;
// if the two nearest floating-point numbers bracketing an unrepresentable infinitely precise result are equally near,
// it will return the one with an even least significant digit.
//
// IEEE-754 roundTiesToEven
type RoundTiesToEven struct{}

func (RoundTiesToEven) finiteOverflow(_ bool) bool {
	return false
}

// RoundTiesToOdd rounds infinitely precise results to the floating-point numbers
// (possibly ±∞) nearest to the infinitely precise result;
// if the two nearest floating-point numbers bracketing an unrepresentable infinitely precise result are equally near,
// it will return the one with an odd least significant digit.
type RoundTiesToOdd struct{}

func (RoundTiesToOdd) finiteOverflow(_ bool) bool {
	return false
}
