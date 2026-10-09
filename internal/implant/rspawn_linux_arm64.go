//go:build linux && arm64
// +build linux,arm64

package implant

import "syscall"


const (
	regX0 = iota
	regX1
	regX2
	regX3
	regX4
	regX5
	regX8
)

func setMmapRegsArch(regs *syscall.PtraceRegs, size uint64) {
	regs.Regs[regX8] = 222
	regs.Regs[0] = 0
	regs.Regs[1] = size
	regs.Regs[2] = 7
	regs.Regs[3] = 0x22
	regs.Regs[4] = ^uint64(0)
	regs.Regs[5] = 0
}

func getRetRegArch(regs *syscall.PtraceRegs) uint64 {
	return regs.Regs[0]
}

func getPCRegArch(regs *syscall.PtraceRegs) uint64 {
	return regs.Pc
}

func setPCRegArch(regs *syscall.PtraceRegs, val uint64) {
	regs.Pc = val
}

func getSPRegArch(regs *syscall.PtraceRegs) uint64 {
	return regs.Sp
}

func setSPRegArch(regs *syscall.PtraceRegs, val uint64) {
	regs.Sp = val
}



func prepareReturnArch(pid int, regs *syscall.PtraceRegs, origPC uint64) error {
	_ = pid
	regs.Regs[30] = origPC
	return nil
}
