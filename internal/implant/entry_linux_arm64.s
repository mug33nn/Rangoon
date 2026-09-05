//go:build linux && arm64

TEXT unixCallEntry(SB), $0-32
	MOVD entry+0(FP), R9
	MOVD args+8(FP), R0
	MOVD argsLen+16(FP), R1
	BL   (R9)
	MOVD R0, ret+24(FP)
	RET
