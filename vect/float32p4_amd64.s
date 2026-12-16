#include "textflag.h"

// func zerops(d *Vect4S)
TEXT ·zerops(SB),NOSPLIT,$0
	MOVQ d+0(FP), AX

	XORPS X0, X0

	MOVAPS X0, (AX)
	RET

// func zero3ps(d, u *Vect4S)
	MOVQ d+0(FP), AX
	MOVQ d+8(FP), CX
	MOVQ d+8(FP), BX

	MOVAPS (CX), X0
	MOVAPS (BX), X1

	MOVAPS X0, (AX)
	RET

// func splatps(d *Vect4S, f float32)
TEXT ·splatps(SB),NOSPLIT,$0
	MOVQ d+0(FP), AX
	MOVD d+8(FP), X0

	SHUFPS $0x00, X0, X0

	MOVAPS X0, (AX)
	RET

// func splatwps(d, v *Vect4S)
TEXT ·splatwps(SB),NOSPLIT,$0
	MOVQ d+0(FP), AX
	MOVQ v+8(FP), CX
	MOVD   0(CX), X0

	SHUFPS $0x00, X0, X0

	MOVAPS X0, (AX)
	RET

// func splatxps(d, v *Vect4S)
TEXT ·splatxps(SB),NOSPLIT,$0
	MOVQ d+0(FP), AX
	MOVQ v+8(FP), CX
	MOVD   4(CX), X0

	SHUFPS $0x00, X0, X0

	MOVAPS X0, (AX)
	RET

// func splatyps(d, v *Vect4S)
TEXT ·splatyps(SB),NOSPLIT,$0
	MOVQ d+0(FP), AX
	MOVQ v+8(FP), CX
	MOVD   8(CX), X0

	SHUFPS $0x00, X0, X0

	MOVAPS X0, (AX)
	RET

// func splatzps(d, v *Vect4S)
TEXT ·splatzps(SB),NOSPLIT,$0
	MOVQ d+0(FP), AX
	MOVQ v+8(FP), CX
	MOVD  12(CX), X0

	SHUFPS $0b00_00_00_00, X0, X0

	MOVAPS X0, (AX)
	RET

// func movps(d, v *Vect4S)
TEXT ·movps(SB),NOSPLIT,$0
	MOVQ d+0(FP), AX
	MOVQ v+8(FP), CX

	MOVAPS (CX), X0

	MOVAPS X0, (AX)
	RET

// func roundps(d, v *Vect4S)
TEXT ·roundps(SB),NOSPLIT,$0
	MOVQ d+0(FP), AX
	MOVQ v+8(FP), CX

	ROUNDPS $0b00, (CX), X0

	MOVAPS X0, (AX)
	RET

// func floorps(d, v *Vect4S)
TEXT ·floorps(SB),NOSPLIT,$0
	MOVQ d+0(FP), AX
	MOVQ v+8(FP), CX

	ROUNDPS $0b01, (CX), X0

	MOVAPS X0, (AX)
	RET

// func ceilps(d, v *Vect4S)
TEXT ·ceilps(SB),NOSPLIT,$0
	MOVQ d+0(FP), AX
	MOVQ v+8(FP), CX

	ROUNDPS $0b10, (CX), X0

	MOVAPS X0, (AX)
	RET

// func truncps(d, v *Vect4S)
TEXT ·truncps(SB),NOSPLIT,$0
	MOVQ d+0(FP), AX
	MOVQ v+8(FP), CX

	ROUNDPS $0b11, (CX), X0

	MOVAPS X0, (AX)
	RET

// func addps(d, v, u *Vect4S)
TEXT ·addps(SB),NOSPLIT,$0
	MOVQ  d+0(FP), AX
	MOVQ  v+8(FP), CX
	MOVQ u+16(FP), BX

	MOVAPS (CX), X0
	ADDPS  (BX), X0

	MOVAPS X0, (AX)
	RET

// func subps(d, v, u *Vect4S)
TEXT ·subps(SB),NOSPLIT,$0
	MOVQ  d+0(FP), AX
	MOVQ  v+8(FP), CX
	MOVQ u+16(FP), BX
	
	MOVAPS (CX), X0
	SUBPS  (BX), X0

	MOVAPS X0, (AX)
	RET

// func negps(d, v *Vect4S)
TEXT ·negps(SB),NOSPLIT,$0
	MOVQ d+0(FP), AX
	MOVQ v+8(FP), CX
	
	XORPS   X0, X0
	SUBPS (CX), X0

	MOVAPS X0, (AX)
	RET

// func conjps(d, v *Vect4S)
TEXT ·conjps(SB),NOSPLIT,$0
	MOVQ d+0(FP), AX
	MOVQ v+8(FP), CX

	MOVAPS (CX), X0

	XORPS X1, X1
	SUBPS X0, X1

	BLENDPS $0b1110, X1, X0

	MOVAPS X0, (AX)
	RET

// func absps(d, v *Vect4S)
TEXT ·absps(SB),NOSPLIT,$0
	MOVQ d+0(FP), AX
	MOVQ v+8(FP), CX

	XORPS   X0, X0
	SUBPS (CX), X0
	MAXPS (CX), X0

	MOVAPS X0, (AX)
	RET

// func minps(d, v, u *Vect4S)
TEXT ·minps(SB),NOSPLIT,$0
	MOVQ  d+0(FP), AX
	MOVQ  v+8(FP), CX
	MOVQ u+16(FP), BX
	
	MOVAPS (CX), X0
	MINPS  (BX), X0

	MOVAPS X0, (AX)
	RET

// func maxps(d, v, u *Vect4S)
TEXT ·maxps(SB),NOSPLIT,$0
	MOVQ  d+0(FP), AX
	MOVQ  v+8(FP), CX
	MOVQ u+16(FP), BX
	
	MOVAPS (CX), X0
	MAXPS  (BX), X0

	MOVAPS X0, (AX)
	RET

// func scaleps(d, v *Vect4S, s float32)
TEXT ·scaleps(SB),NOSPLIT,$0
	MOVQ  d+0(FP), AX
	MOVQ  v+8(FP), CX
	MOVQ u+16(FP), X0

	SHUFPS $0x00, X0, X0
	MULPS  (CX), X0

	MOVAPS X0, (AX)
	RET

// func mulps(d, v, u *Vect4S)
TEXT ·mulps(SB),NOSPLIT,$0
	MOVQ  d+0(FP), AX
	MOVQ  v+8(FP), CX
	MOVQ u+16(FP), BX
	
	MOVAPS (CX), X0
	MULPS  (BX), X0

	MOVAPS X0, (AX)
	RET

// func divps(d, v, u *Vect4S)
TEXT ·divps(SB),NOSPLIT,$0
	MOVQ  d+0(FP), AX
	MOVQ  v+8(FP), CX
	MOVQ u+16(FP), BX
	
	MOVAPS (CX), X0
	DIVPS  (BX), X0

	MOVAPS X0, (AX)
	RET

// func sqrtps(d, v *Vect4S)
TEXT ·sqrtps(SB),NOSPLIT,$0
	MOVQ d+0(FP), AX
	MOVQ v+8(FP), CX
	
	SQRTPS (CX), X0

	MOVAPS X0, (AX)
	RET

// func rsqrtps(d, v *Vect4S)
TEXT ·rsqrtps(SB),NOSPLIT,$0
	MOVQ d+0(FP), AX
	MOVQ v+8(FP), CX
	
	// RSQRTPS (CX), X0

	SQRTPS (CX), X1

	XORPS     X0, X0
	MOVSS   $1.0, X0
	SHUFPS $0x00, X0, X0

	DIVPS X1, X0

	MOVAPS X0, (AX)
	RET

// func rcpps(d, v *Vect4S)
TEXT ·rcpps(SB),NOSPLIT,$0
	MOVQ d+0(FP), AX
	MOVQ v+8(FP), CX
	
	// RCPPS (CX), X0

	XORPS     X0, X0
	MOVSS   $1.0, X0
	SHUFPS $0x00, X0, X0

	DIVSS (CX), X0

	MOVAPS X0, (AX)
	RET

// func notps(d, v *Vect4S)
TEXT ·notps(SB),NOSPLIT,$0
	MOVQ  d+0(FP), AX
	MOVQ  v+8(FP), CX

	XORPS   X0, X0
	CMPPS   X0, X0, 0

	XORPS (CX), X0

	MOVAPS X0, (AX)
	RET

// func andps(d, v, u *Vect4S)
TEXT ·andps(SB),NOSPLIT,$0
	MOVQ  d+0(FP), AX
	MOVQ  v+8(FP), CX
	MOVQ u+16(FP), BX

	MOVAPS (CX), X0
	ANDPS  (BX), X0

	MOVAPS X0, (AX)
	RET

// func andnps(d, v, u *Vect4S)
TEXT ·andnps(SB),NOSPLIT,$0
	MOVQ  d+0(FP), AX
	MOVQ  v+8(FP), CX
	MOVQ u+16(FP), BX

	MOVAPS (BX), X0
	ANDNPS (CX), X0 // NOTE: ANDN = not(DEST) and SRC

	MOVAPS X0, (AX)
	RET

// func orps(d, v, u *Vect4S)
TEXT ·orps(SB),NOSPLIT,$0
	MOVQ  d+0(FP), AX
	MOVQ  v+8(FP), CX
	MOVQ u+16(FP), BX

	MOVAPS (CX), X0
	ORPS   (BX), X0

	MOVAPS X0, (AX)
	RET

// func xorps(d, v, u *Vect4S)
TEXT ·xorps(SB),NOSPLIT,$0
	MOVQ  d+0(FP), AX
	MOVQ  v+8(FP), CX
	MOVQ u+16(FP), BX

	MOVAPS (CX), X0
	XORPS  (BX), X0

	MOVAPS X0, (AX)
	RET

// func cmpeqps(d, v, u *Vect4S)
TEXT ·cmpeqps(SB),NOSPLIT,$0
	MOVQ  d+0(FP), AX
	MOVQ  v+8(FP), CX
	MOVQ u+16(FP), BX

	MOVAPS (CX), X0
	CMPPS  (BX), X0, $0

	MOVAPS X0, (AX)
	RET

// func cmpneqps(d, v, u *Vect4S)
TEXT ·cmpneqps(SB),NOSPLIT,$0
	MOVQ  d+0(FP), AX
	MOVQ  v+8(FP), CX
	MOVQ u+16(FP), BX

	MOVAPS (CX), X0
	CMPPS  (BX), X0, $4

	MOVAPS X0, (AX)
	RET

// func cmpltps(d, v, u *Vect4S)
TEXT ·cmpltps(SB),NOSPLIT,$0
	MOVQ  d+0(FP), AX
	MOVQ  v+8(FP), CX
	MOVQ u+16(FP), BX

	MOVAPS (CX), X0
	CMPPS  (BX), X0, $1

	MOVAPS X0, (AX)
	RET

// func cmpgteps(d, v, u *Vect4S)
TEXT ·cmpgteps(SB),NOSPLIT,$0
	MOVQ  d+0(FP), AX
	MOVQ  v+8(FP), CX
	MOVQ u+16(FP), BX

	MOVAPS (CX), X0
	CMPPS  (BX), X0, $5

	MOVAPS X0, (AX)
	RET

// func cmplteps(d, v, u *Vect4S)
TEXT ·cmplteps(SB),NOSPLIT,$0
	MOVQ  d+0(FP), AX
	MOVQ  v+8(FP), CX
	MOVQ u+16(FP), BX

	MOVAPS (CX), X0
	CMPPS  (BX), X0, $2

	MOVAPS X0, (AX)
	RET

// func cmpgtps(d, v, u *Vect4S)
TEXT ·cmpgtps(SB),NOSPLIT,$0
	MOVQ  d+0(FP), AX
	MOVQ  v+8(FP), CX
	MOVQ u+16(FP), BX

	MOVAPS (CX), X0
	CMPPS  (BX), X0, $6

	MOVAPS X0, (AX)
	RET

// func cmpunordps(d, v, u *Vect4S)
TEXT ·cmpunordps(SB),NOSPLIT,$0
	MOVQ  d+0(FP), AX
	MOVQ  v+8(FP), CX
	MOVQ u+16(FP), BX

	MOVAPS (CX), X0
	CMPPS  (BX), X0, $3

	MOVAPS X0, (AX)
	RET

// func cmpordps(d, v, u *Vect4S)
TEXT ·cmpordps(SB),NOSPLIT,$0
	MOVQ  d+0(FP), AX
	MOVQ  v+8(FP), CX
	MOVQ u+16(FP), BX

	MOVAPS (CX), X0
	CMPPS  (BX), X0, $7

	MOVAPS X0, (AX)
	RET

// func gaddps(d, v *Vect4S)
TEXT ·haddps(SB),NOSPLIT,$0
	MOVQ d+0(FP), AX
	MOVQ v+8(FP), CX

	MOVAPS (CX), X0
	HADDPS   X0, X0
	HADDPS   X0, X0

	MOVAPS X0, (AX)
	RET

// func hsubps(d, v *Vect4S)
TEXT ·hsubps(SB),NOSPLIT,$0
	MOVQ d+0(FP), AX
	MOVQ v+8(FP), CX

	MOVAPS (CX), X0

	XORPS X1, X1
	SUBPS X0, X1
	BLENDPS $0b1000, X1, X0

	HSUBPS   X0, X0
	HSUBPS   X0, X0

	MOVAPS X0, (AX)
	RET

// func addsubps(d, v, u *Vect4S)
TEXT ·addsubps(SB),NOSPLIT,$0
	MOVQ  d+0(FP), AX
	MOVQ  v+8(FP), CX
	MOVQ u+16(FP), BX

	MOVAPS   (CX), X0
	ADDSUBPS (BX), X0

	MOVAPS X0, (AX)
	RET

// func dotps(d, v, u *Vect4S)
TEXT ·dotps(SB),NOSPLIT,$0
	MOVQ  d+0(FP), AX
	MOVQ  v+8(FP), CX
	MOVQ u+16(FP), BX

	MOVAPS (CX), X0
 	DPPS   $0b1110_0001, (BX), X0

	MOVAPS X0, (AX)
	RET

// func lenps(d, v *Vect4S)
TEXT ·lenps(SB),NOSPLIT,$0
	MOVQ d+0(FP), AX
	MOVQ v+8(FP), CX

	MOVAPS (CX), X0
 	DPPS   $0b1110_0001, X0, X0
	SQRTSS X0, X0

	MOVAPS X0, (AX)
	RET

// func normps(d, v *Vect4S)
TEXT ·normps(SB),NOSPLIT,$0
	MOVQ d+0(FP), AX
	MOVQ v+8(FP), CX

	MOVAPS (CX), X0

	MOVAPS X0, X1
 	DPPS   $0b1110_0001, X1, X1
	SQRTSS    X1, X1
	SHUFPS $0x00, X1, X1

	DIVPS X1, X0

	MOVAPS X0, (AX)
	RET

// func crossps(d, v, u *Vect4S)
TEXT ·crossps(SB),NOSPLIT,$0
	MOVQ  d+0(FP), AX
	MOVQ  v+8(FP), CX
	MOVQ u+16(FP), BX

	MOVAPS (CX), X0
	MOVAPS   X0, X2
	SHUFPS $0b01_11_10_00, X0, X0

	MOVAPS (BX), X1
	MOVAPS   X1, X3
	SHUFPS $0b10_01_11_00, X1, X1

	MULPS X1, X0

	SHUFPS $0b10_01_11_00, X2, X2
	SHUFPS $0b01_11_10_00, X3, X3

	MULPS X2, X3
	SUBPS X3, X0

	MOVAPS X0, (AX)
	RET

// func qmulps(d, v, u *Vect4S)
TEXT ·qmulps(SB),NOSPLIT,$0
	MOVQ  d+0(FP), AX
	MOVQ  v+8(FP), CX
	MOVQ u+16(FP), BX

	MOVAPS (CX), X0                  // v.z, v.y, v.x, v.w
	MOVAPS   X0, X3

	XORPS X2, X2
	SUBPS X0, X2                     // -v.z, -v.y, -v.x, -v.w

	MOVAPS X2, X1
	BLENDPS $0b1001, X0, X1          // +v.z, -v.y, -v.x, +v.w

	// SHUFPS $0b11_10_01_00, X0, X0 // +z, +y, +x, +w
	SHUFPS $0b10_11_00_01, X1, X1    // -y, +z, +w, -x  BLENDPS
	SHUFPS $0b01_00_11_10, X0, X2    // +x, +w, -z, -y  SHUFPS
	SHUFPS $0b00_01_10_11, X3, X3    // +w, -x, +y, -z  ADDSUBPS

	MOVAPS (BX), X4

	MOVAPS    X4, X5
	SHUFPS $0x00, X5, X5
	MULPS     X5, X0

	MOVAPS    X4, X5
	SHUFPS $0x55, X5, X5
	MULPS     X5, X1
	ADDPS     X1, X0

	MOVAPS    X4, X5
	SHUFPS $0xAA, X5, X5
	MULPS     X5, X2

	SHUFPS $0xFF, X4, X4
	MULPS     X4, X3
	ADDSUBPS  X3, X2

	ADDPS X2, X0

	MOVAPS X0, (AX)
	RET

// func qdivps(d, v, u *Vect4S)
TEXT ·qdivps(SB),NOSPLIT,$0
	MOVQ  d+0(FP), AX
	MOVQ  v+8(FP), CX
	MOVQ u+16(FP), BX

	MOVAPS (CX), X0                  // v.z, v.y, v.x, v.w
	MOVAPS X0, X3

	XORPS X1, X1
	SUBPS X0, X1                     // -v.z, -v.y, -v.x, -v.w

	MOVAPS X1, X2
	BLENDPS $0b0110, X0, X2          // -v.z, +v.y, +v.x, -v.w

	// SHUFPS $0b11_10_01_00, X0, X0 // +z, +y, +x, +w
	SHUFPS $0b10_11_00_01, X1, X1    // -y, +z, -w, +x  -ADDSUBPS
	SHUFPS $0b01_00_11_10, X2, X2    // +x, -w, -z, +y  BLENDPS
	SHUFPS $0b01_00_10_11, X1, X3    // -w, -x, +y, +z  SHUFPS

	MOVAPS (BX), X4

	MOVAPS    X4, X5
	SHUFPS $0x00, X5, X5
	MULPS     X5, X0

	MOVAPS    X4, X5
	SHUFPS $0x55, X5, X5
	MULPS     X5, X1
	ADDSUBPS  X1, X0

	MOVAPS    X4, X5
	SHUFPS $0xAA, X5, X5
	MULPS     X5, X2

	MOVAPS X4, X5
	DPPS $0b1111_1111, X5, X5

	SHUFPS $0xFF, X4, X4
	MULPS     X4, X3
	ADDPS     X3, X2

	ADDPS X2, X0

	DIVPS X5, X0

	MOVAPS X0, (AX)
	RET

// func expps(d, v *Vect4S)
TEXT ·expps(SB),NOSPLIT,$0
	MOVQ  d+0(FP), AX
	MOVQ  v+8(FP), CX

	MOVL (CX), BX
	ANDL $0x7fff_ffff, BX

	RET

// func powps(d, v *Vect4S, p float32)
TEXT ·powps(SB),NOSPLIT,$0
	MOVQ  d+0(FP), AX
	MOVQ  v+8(FP), CX
	MOVQ u+16(FP), X0

	MULSS   $0x1.715476p+00, X0 // Log2E
	ROUNDPS $0b01, X0, X1
	UCOMISS X1,    X2
	MOVSS   X0,    X3
	SUBSS   X1,    X3
	// X0: p*log2e, X1: floor(p*log2e), X2: int(X1), X3: f

	RET

// func hamiltonps(d, v, u *Vect4S)
TEXT ·hamiltonps(SB),NOSPLIT,$0
	MOVQ  d+0(FP), AX
	MOVQ  v+8(FP), CX
	MOVQ u+16(FP), BX

	MOVAPS (CX), X0

	MOVAPS (BX), X1
	MOVAPS   X1, X2
	MOVAPS   X1, X3
	MOVAPS   X1, X4

	SHUFPS $0x00, X1, X1
	MULPS     X0, X1

	SHUFPS $0x55, X2, X2
	MULPS     X0, X2
	ADDPS     X2, X1

	SHUFPS $0xAA, X3, X3
	MULPS     X0, X3

	SHUFPS $0xFF, X4, X4
	MULPS     X4, X0
	ADDPS     X3, X0

	ADDPS X1, X0

	MOVAPS X0, (AX)
	RET

