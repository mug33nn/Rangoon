package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println("hello from Rangoon WASM module")
	fmt.Println("hostname:", envOrDash("HOSTNAME"))                // Changed from RANGOON_HOSTNAME
	fmt.Println("os/arch:", envOrDash("OS")+"/"+envOrDash("ARCH")) // Changed from RANGOON_OS/RANGOON_ARCH
	if len(os.Args) > 1 {
		fmt.Println("args:", os.Args[1:])
	}
}

func envOrDash(key string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return "-"
}
