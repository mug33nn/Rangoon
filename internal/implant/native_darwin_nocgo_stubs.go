//go:build darwin && !cgo
// +build darwin,!cgo

package implant

import "fmt"

func runWASMModule(_ string, _ []string) (string, error) {
	return "", fmt.Errorf("wasm runner requires a darwin cgo build")
}

func runMachOModule(_ string, _ []string) (string, error) {
	return "", fmt.Errorf("Mach-O runner requires a darwin cgo build")
}

func loadAndRunBOF(_, _ string) (string, error) {
	return "", fmt.Errorf("BOF runner requires a darwin cgo build")
}

func runDylibModule(_ string) (string, error) {
	return "", fmt.Errorf("dylib runner requires a darwin cgo build")
}

func executeMachOObject(_ []byte, _ []byte) (string, error) {
	return "", fmt.Errorf("Mach-O object runner requires a darwin cgo build")
}

func runPayload(_, payloadType string) (string, error) {
	if payloadType == "" {
		payloadType = "auto"
	}
	return "", fmt.Errorf("%s payload runner requires a darwin cgo build", payloadType)
}

func rinjectInject(pid int, _ []byte) (string, error) {
	return "", fmt.Errorf("rinject requires a darwin cgo build (pid %d)", pid)
}

func rspawnInjectReal(_ *agent) (string, error) {
	return "", fmt.Errorf("rspawn requires a darwin cgo build")
}
