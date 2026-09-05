//go:build !darwin && !linux
// +build !darwin,!linux

package implant

import "fmt"

func rinjectInject(pid int, sc []byte) (string, error) {
	return "", fmt.Errorf("rinject: process injection is darwin/linux-only")
}
