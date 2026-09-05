//go:build !darwin && !linux
// +build !darwin,!linux

package implant

import "fmt"

func runWASMModule(_ string, _ []string) (string, error) {
	return "", fmt.Errorf("wasm: unavailable in this build")
}

func runMachOModule(_ string, _ []string) (string, error) {
	return "", fmt.Errorf("macho: unavailable in this build")
}

func loadAndRunBOF(_, _ string) (string, error) {
	return "", fmt.Errorf("bof: unavailable in this build")
}

func runDylibModule(_ string) (string, error) {
	return "", fmt.Errorf("dylib: unavailable in this build")
}

func executeMachOObject(_ []byte, _ []byte) (string, error) {
	return "", fmt.Errorf("object: unavailable in this build")
}

func runPayload(_, payloadType string) (string, error) {
	if payloadType == "" {
		payloadType = "native"
	}
	return "", fmt.Errorf("%s payload: unavailable in this build", payloadType)
}
