//go:build linux && amd64

TEXT unixCallEntry(SB), $0-32
	MOVQ entry+0(FP), AX
	MOVQ args+8(FP), DI
	MOVQ argsLen+16(FP), SI
	CALL AX
	MOVQ AX, ret+24(FP)
	RET
