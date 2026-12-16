package bits

import (
	"testing"
)

func TestTo(t *testing.T) {
	t.Log(To[Uint8](42))
	t.Log(To[Uint8](-42))
	t.Log(Pow2[Uint8](4))
	t.Log(Pow2m1[Uint8](4))
	t.Log(To[Uint16](42))
	t.Log(To[Uint32](42))
	t.Log(To[Uint64](42))
	t.Log(To[Uint128](42))
}
