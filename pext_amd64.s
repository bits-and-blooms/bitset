//go:build amd64 && gc && !purego
// +build amd64,gc,!purego

#include "textflag.h"

// func cpuid(leaf uint32) (a, b, c, d uint32)
TEXT ·cpuid(SB), NOSPLIT, $0-24
	MOVL leaf+0(FP), AX
	XORL CX, CX
	CPUID
	MOVL AX, a+8(FP)
	MOVL BX, b+12(FP)
	MOVL CX, c+16(FP)
	MOVL DX, d+20(FP)
	RET

// func pextBMI2(w, m uint64) uint64
TEXT ·pextBMI2(SB), NOSPLIT, $0-24
	MOVQ w+0(FP), AX
	MOVQ m+8(FP), CX
	PEXTQ CX, AX, AX
	MOVQ AX, ret+16(FP)
	RET

// func pdepBMI2(w, m uint64) uint64
TEXT ·pdepBMI2(SB), NOSPLIT, $0-24
	MOVQ w+0(FP), AX
	MOVQ m+8(FP), CX
	PDEPQ CX, AX, AX
	MOVQ AX, ret+16(FP)
	RET
