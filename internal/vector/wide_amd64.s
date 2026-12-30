#include "textflag.h"

// Eight numbers at once are four complex ones, real and imaginary in turn. vector.go has the same loops
// in Go, and vector_test.go compares them.

// Changes the sign of the imaginary parts.
DATA odd<>+0(SB)/8, $0x8000000000000000
DATA odd<>+8(SB)/8, $0x8000000000000000
DATA odd<>+16(SB)/8, $0x8000000000000000
DATA odd<>+24(SB)/8, $0x8000000000000000
GLOBL odd<>(SB), RODATA|NOPTR, $32

// func filterWide(taps *float32, x *complex64, n int) complex64
TEXT ·filterWide(SB), NOSPLIT, $0-32
	MOVQ taps+0(FP), SI
	MOVQ x+8(FP), DI
	MOVQ n+16(FP), CX
	VXORPS Y0, Y0, Y0
	VXORPS Y1, Y1, Y1

more:
	// Each tap twice, for the real and the imaginary part.
	VPMOVZXDQ (SI), Y2
	VPMOVZXDQ 16(SI), Y3
	VMOVSLDUP Y2, Y2
	VMOVSLDUP Y3, Y3
	VFMADD231PS (DI), Y2, Y0
	VFMADD231PS 32(DI), Y3, Y1
	ADDQ $32, SI
	ADDQ $64, DI
	SUBQ $8, CX
	JG   more

	VADDPS       Y1, Y0, Y0
	VEXTRACTF128 $1, Y0, X1
	VADDPS       X1, X0, X0
	VPERMILPD    $1, X0, X1
	VADDPS       X1, X0, X0
	VMOVSHDUP    X0, X1
	VMOVSS       X0, ret_real+24(FP)
	VMOVSS       X1, ret_imag+28(FP)
	VZEROUPPER
	RET

// Multiplies x by a number whose real part fills re and whose imaginary part fills im.
#define TURN(x, re, im, tmp) \
	VPERMILPS      $0xB1, x, tmp \
	VMULPS         im, tmp, tmp \
	VFMADDSUB213PS tmp, re, x

// From the four values a, b, c and d: a becomes the first result, and b, c and d the others before they
// are turned. Uses s and t.
#define FOUR(a, b, c, d, s, t) \
	VSUBPS    c, a, s \
	VADDPS    c, a, a \
	VSUBPS    d, b, t \
	VADDPS    d, b, b \
	VPERMILPS $0xB1, t, t \
	VXORPS    odd<>(SB), t, t \
	VSUBPS    b, a, c \
	VADDPS    b, a, a \
	VADDPS    t, s, b \
	VSUBPS    t, s, d

// func mulWide(out, a, b *complex64, n int)
TEXT ·mulWide(SB), NOSPLIT, $0-32
	MOVQ out+0(FP), DI
	MOVQ a+8(FP), SI
	MOVQ b+16(FP), DX
	MOVQ n+24(FP), CX

more:
	VMOVUPS   (SI), Y0
	VMOVSLDUP (DX), Y1
	VMOVSHDUP (DX), Y2
	TURN(Y0, Y1, Y2, Y3)
	VMOVUPS   Y0, (DI)
	ADDQ      $32, SI
	ADDQ      $32, DX
	ADDQ      $32, DI
	SUBQ      $4, CX
	JG        more
	VZEROUPPER
	RET

// func turnWide(x *complex64, w *[4]complex64, by complex64, n int)
TEXT ·turnWide(SB), NOSPLIT, $0-32
	MOVQ         x+0(FP), DI
	MOVQ         w+8(FP), SI
	VBROADCASTSS by_real+16(FP), Y4
	VBROADCASTSS by_imag+20(FP), Y5
	MOVQ         n+24(FP), CX
	VMOVUPS      (SI), Y0

more:
	VMOVSLDUP Y0, Y1
	VMOVSHDUP Y0, Y2
	VMOVUPS   (DI), Y6
	TURN(Y6, Y1, Y2, Y3)
	VMOVUPS   Y6, (DI)
	TURN(Y0, Y4, Y5, Y3)
	ADDQ      $32, DI
	SUBQ      $4, CX
	JG        more
	VMOVUPS   Y0, (SI)
	VZEROUPPER
	RET

// func learnWide(w, seen, e *complex64, weight *float32, rate float32, n int)
TEXT ·learnWide(SB), NOSPLIT, $0-48
	MOVQ         w+0(FP), DI
	MOVQ         seen+8(FP), SI
	MOVQ         e+16(FP), DX
	MOVQ         weight+24(FP), R8
	VBROADCASTSS rate+32(FP), Y8
	MOVQ         n+40(FP), CX

more:
	VMOVUPS   (SI), Y0
	VXORPS    odd<>(SB), Y0, Y0
	VMOVSLDUP (DX), Y1
	VMOVSHDUP (DX), Y2
	TURN(Y0, Y1, Y2, Y3)

	// Each weight twice, for the real and the imaginary part.
	VPMOVZXDQ   (R8), Y4
	VMOVSLDUP   Y4, Y4
	VMULPS      Y8, Y4, Y4
	VFMADD213PS (DI), Y4, Y0
	VMOVUPS     Y0, (DI)
	ADDQ        $32, SI
	ADDQ        $32, DX
	ADDQ        $32, DI
	ADDQ        $16, R8
	SUBQ        $4, CX
	JG          more
	VZEROUPPER
	RET

// func firstWide(dst, src, w1, w2, w3 *complex64, n, done int)
TEXT ·firstWide(SB), NOSPLIT, $0-56
	MOVQ dst+0(FP), DI
	MOVQ src+8(FP), SI
	MOVQ w1+16(FP), R8
	MOVQ w2+24(FP), R9
	MOVQ w3+32(FP), R10
	MOVQ n+40(FP), DX
	MOVQ done+48(FP), CX
	SHLQ $3, DX               // A quarter, in bytes.
	LEAQ (DX)(DX*2), R11

more:
	VMOVUPS (SI), Y0
	VMOVUPS (SI)(DX*1), Y1
	VMOVUPS (SI)(DX*2), Y2
	VMOVUPS (SI)(R11*1), Y3
	FOUR(Y0, Y1, Y2, Y3, Y4, Y5)
	VMOVSLDUP (R8), Y6
	VMOVSHDUP (R8), Y7
	TURN(Y1, Y6, Y7, Y5)
	VMOVSLDUP (R9), Y6
	VMOVSHDUP (R9), Y7
	TURN(Y2, Y6, Y7, Y5)
	VMOVSLDUP (R10), Y6
	VMOVSHDUP (R10), Y7
	TURN(Y3, Y6, Y7, Y5)

	// Rows become columns, one complex number being one piece.
	VUNPCKLPD  Y1, Y0, Y4
	VUNPCKHPD  Y1, Y0, Y5
	VUNPCKLPD  Y3, Y2, Y6
	VUNPCKHPD  Y3, Y2, Y7
	VPERM2F128 $0x20, Y6, Y4, Y0
	VPERM2F128 $0x20, Y7, Y5, Y1
	VPERM2F128 $0x31, Y6, Y4, Y2
	VPERM2F128 $0x31, Y7, Y5, Y3
	VMOVUPS    Y0, (DI)
	VMOVUPS    Y1, 32(DI)
	VMOVUPS    Y2, 64(DI)
	VMOVUPS    Y3, 96(DI)
	ADDQ       $32, SI
	ADDQ       $32, R8
	ADDQ       $32, R9
	ADDQ       $32, R10
	ADDQ       $128, DI
	SUBQ       $4, CX
	JG         more
	VZEROUPPER
	RET

// func stageWide(dst, src, w *complex64, stretch, n int)
TEXT ·stageWide(SB), NOSPLIT, $0-40
	MOVQ dst+0(FP), DI
	MOVQ src+8(FP), SI
	MOVQ w+16(FP), R8
	MOVQ stretch+24(FP), R12
	MOVQ n+32(FP), DX
	SHLQ $3, R12              // Both in bytes.
	SHLQ $3, DX
	LEAQ (DX)(DX*2), R11
	LEAQ (SI)(DX*1), R13      // Where the first quarter ends.
	LEAQ (R12)(R12*2), R10

next:
	VBROADCASTSS 0(R8), Y8
	VBROADCASTSS 4(R8), Y9
	VBROADCASTSS 8(R8), Y10
	VBROADCASTSS 12(R8), Y11
	VBROADCASTSS 16(R8), Y12
	VBROADCASTSS 20(R8), Y13
	MOVQ         R12, CX

more:
	VMOVUPS (SI), Y0
	VMOVUPS (SI)(DX*1), Y1
	VMOVUPS (SI)(DX*2), Y2
	VMOVUPS (SI)(R11*1), Y3
	FOUR(Y0, Y1, Y2, Y3, Y4, Y5)
	TURN(Y1, Y8, Y9, Y5)
	TURN(Y2, Y10, Y11, Y5)
	TURN(Y3, Y12, Y13, Y5)
	VMOVUPS Y0, (DI)
	VMOVUPS Y1, (DI)(R12*1)
	VMOVUPS Y2, (DI)(R12*2)
	VMOVUPS Y3, (DI)(R10*1)
	ADDQ    $32, SI
	ADDQ    $32, DI
	SUBQ    $32, CX
	JG      more
	ADDQ    R10, DI
	ADDQ    $24, R8
	CMPQ    SI, R13
	JB      next
	VZEROUPPER
	RET
