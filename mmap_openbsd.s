// Copyright (c) 2020 Meng Huang (mhboy@outlook.com)
// This package is licensed under a MIT license that can be found in the LICENSE file.

//go:build !mips64 && go1.17
// +build !mips64,go1.17

#include "go_asm.h"
#include "textflag.h"

TEXT libc_msync_trampoline<>(SB),NOSPLIT,$0-0
	// ppc64 invokes libc symbols via CALL/RET instead of JMP.
#ifdef GOARCH_ppc64
	CALL	libc_msync(SB)
	RET
#else
	JMP	libc_msync(SB)
#endif

GLOBL	·libc_msync_trampoline_addr(SB), RODATA, $const_ptrSize
DATA	·libc_msync_trampoline_addr(SB)/const_ptrSize, $libc_msync_trampoline<>(SB)
