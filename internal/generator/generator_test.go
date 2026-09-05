package generator

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestBuildNativeExecutable(t *testing.T) {
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	oldWd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(repoRoot); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := os.Chdir(oldWd); err != nil {
			t.Fatal(err)
		}
	}()

	opts := Defaults("127.0.0.1:8443", "test-psk")
	opts.GOOS = runtime.GOOS
	opts.GOARCH = runtime.GOARCH
	opts.OutDir = t.TempDir()
	opts.OutputName = "agent-native"

	res, err := Build(opts)
	if err != nil {
		t.Fatalf("Build() failed: %v", err)
	}
	data, err := os.ReadFile(res.Path)
	if err != nil {
		t.Fatalf("read output: %v", err)
	}
	if !hasExecutableMagic(data) {
		t.Fatalf("payload does not look like Mach-O or ELF")
	}
}

func hasExecutableMagic(data []byte) bool {
	if len(data) < 4 {
		return false
	}
	if data[0] == 0x7f && data[1] == 'E' && data[2] == 'L' && data[3] == 'F' {
		return true
	}
	return (data[0] == 0xcf && data[1] == 0xfa && data[2] == 0xed && data[3] == 0xfe) ||
		(data[0] == 0xfe && data[1] == 0xed && data[2] == 0xfa && data[3] == 0xcf) ||
		(data[0] == 0xca && data[1] == 0xfe && data[2] == 0xba && data[3] == 0xbe)
}
