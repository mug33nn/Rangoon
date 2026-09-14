//go:build darwin

// test_local.go - local Mach-O loader tests without the C2 stack.
// Calls the REAL implant loader (internal/implant/mach_o.go):
//   - object files: full arm64 relocation processing + injected API
//   - executables: in-memory mapping + chained fixups + LC_MAIN
//   - dylibs: temp-file dlopen (v1)
package main

import (
	"encoding/base64"
	"fmt"
	"os"
	"strings"

	"rangoon/internal/implant"
)

func loadB64(path string) []byte {
	b, err := os.ReadFile(path)
	if err != nil {
		fmt.Printf("read %s: %v\n", path, err)
		os.Exit(1)
	}
	data, err := base64.StdEncoding.DecodeString(string(b))
	if err != nil {
		fmt.Printf("decode %s: %v\n", path, err)
		os.Exit(1)
	}
	return data
}

func main() {
	which := "all"
	if len(os.Args) > 1 {
		which = os.Args[1]
	}

	if which == "all" || which == "object" {
		fmt.Println("=== MH_OBJECT (BOF path: relocations + bof API) ===")
		out, err := implant.ExecuteMachOObjectBytes(loadB64("hello_object.b64"), []byte("lab-args"))
		fmt.Println(out)
		if err != nil {
			fmt.Println("object error:", err)
		}
	}

	if which == "all" || which == "exec" || strings.HasPrefix(which, "exec:") {
		file := "hello_exec.b64"
		if strings.HasPrefix(which, "exec:") {
			file = strings.TrimPrefix(which, "exec:")
		}
		fmt.Println("\n=== MH_EXECUTE (in-memory: chained fixups + LC_MAIN) ===")
		out, err := implant.ExecuteMachOExecutableBytes(loadB64(file))
		fmt.Println(out)
		if err != nil {
			fmt.Println("exec error:", err)
		}
	}

	if which == "all" || which == "dylib" {
		fmt.Println("\n=== MH_DYLIB (temp dlopen, v1) ===")
		out, err := implant.LoadDylibBytes(loadB64("hello_dylib.b64"))
		fmt.Println(out)
		if err != nil {
			fmt.Println("dylib error:", err)
		}
	}
}
