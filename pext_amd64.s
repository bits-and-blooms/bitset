//go:build amd64 && gc && !purego
// +build amd64,gc,!purego

#include "textflag.h"

// func hasBMI2() bool
TEXT ·hasBMI2(SB), NOSPLIT, $0-1
	XORL AX, AX
	CPUID
	CMPL AX, $7
	JB unsupported
	MOVL $7, AX
	XORL CX, CX
	CPUID
	// CPUID leaf 7, subleaf 0, EBX bit 8.
	SHRL $8, BX
	ANDL $1, BX
	MOVB BL, ret+0(FP)
	RET
unsupported:
	MOVB $0, ret+0(FP)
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
