//go:build !darwin && !linux
// +build !darwin,!linux

package implant

import "fmt"

func rspawnInjectReal(a *agent) (string, error) {
	return "", fmt.Errorf("rspawn: real process injection is darwin-only in v1")
}
