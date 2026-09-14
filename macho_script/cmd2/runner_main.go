//go:build darwin

package main

import (
	"encoding/base64"
	"fmt"
	"os"

	"rangoon/internal/implant"
)

func main() {
	b, _ := os.ReadFile(os.Args[1])
	data, _ := base64.StdEncoding.DecodeString(string(b))
	out, err := implant.ExecuteMachOObjectBytes(data, nil)
	fmt.Printf("out=%q err=%v\n", out, err)
}
