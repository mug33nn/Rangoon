package implant

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"rangoon/internal/protocol"
)

// Error-path coverage only: none of these cases reach the injector,
// so no process on the test machine is touched.
func TestRInjectUsageValidation(t *testing.T) {
	a := &agent{}

	cases := []struct {
		name string
		args []string
		want string
	}{
		{"no args", nil, "usage: rinject"},
		{"one arg", []string{"123"}, "usage: rinject"},
		{"three args", []string{"123", "/tmp/x", "y"}, "usage: rinject"},
		{"non-numeric pid", []string{"abc", "/tmp/x"}, `invalid pid "abc"`},
		{"negative pid", []string{"-5", "/tmp/x"}, `invalid pid "-5"`},
		{"zero pid", []string{"0", "/tmp/x"}, `invalid pid "0"`},
		{"self pid", []string{strconv.Itoa(os.Getpid()), "/tmp/x"}, "refusing to inject into the agent process itself"},
		{"missing file", []string{"99999", "/nonexistent/rangoon-test-sc.bin"}, "read shellcode"},
		{"bad hex", []string{"99999", "hex:zz"}, "hex literal"},
		{"empty hex", []string{"99999", "hex:"}, "shellcode is empty"},
	}
	for _, tc := range cases {
		res := Execute(protocol.Task{ID: tc.name, Cmd: "rinject", Args: tc.args}, a)
		if res.Error == "" {
			t.Fatalf("%s: expected error, got result:\n%s", tc.name, res.Data)
		}
		if !strings.Contains(res.Error, tc.want) {
			t.Fatalf("%s: error %q does not contain %q", tc.name, res.Error, tc.want)
		}
	}
}

func TestArchHeaderHelpers(t *testing.T) {
	machoArm64 := makeMachOHeader(0x0100000c)
	if got := machOArchOfHeader(machoArm64); got != "arm64" {
		t.Fatalf("machOArchOfHeader arm64 = %q, want arm64", got)
	}

	machoAMD64 := makeMachOHeader(0x01000007)
	if got := machOArchOfHeader(machoAMD64); got != "amd64" {
		t.Fatalf("machOArchOfHeader amd64 = %q, want amd64", got)
	}

	elfArm64 := makeELFHeader(183)
	if got := elfArchOfHeader(elfArm64); got != "arm64" {
		t.Fatalf("elfArchOfHeader arm64 = %q, want arm64", got)
	}

	elfAMD64 := makeELFHeader(62)
	if got := elfArchOfHeader(elfAMD64); got != "amd64" {
		t.Fatalf("elfArchOfHeader amd64 = %q, want amd64", got)
	}

	if got := machOArchOfHeader(make([]byte, 64)); got != "" {
		t.Fatalf("machOArchOfHeader invalid = %q, want empty", got)
	}
	if got := elfArchOfHeader(make([]byte, 64)); got != "" {
		t.Fatalf("elfArchOfHeader invalid = %q, want empty", got)
	}
}

func TestTargetArchOfPath(t *testing.T) {
	var header []byte
	var want string
	switch runtime.GOOS {
	case "darwin":
		header = makeMachOHeader(0x0100000c)
		want = "arm64"
	case "linux":
		header = makeELFHeader(62)
		want = "amd64"
	default:
		t.Skipf("targetArchOfPath is only implemented for darwin/linux, got %s", runtime.GOOS)
	}

	path := filepath.Join(t.TempDir(), "target.bin")
	if err := os.WriteFile(path, header, 0o600); err != nil {
		t.Fatal(err)
	}
	if got := targetArchOfPath(path); got != want {
		t.Fatalf("targetArchOfPath = %q, want %q", got, want)
	}
}

func makeMachOHeader(cpu uint32) []byte {
	hdr := make([]byte, 64)
	hdr[0] = 0xcf
	hdr[1] = 0xfa
	hdr[2] = 0xed
	hdr[3] = 0xfe
	binary.LittleEndian.PutUint32(hdr[4:8], cpu)
	return hdr
}

func makeELFHeader(machine uint16) []byte {
	hdr := make([]byte, 64)
	copy(hdr[:4], []byte("\x7fELF"))
	hdr[4] = 2 // ELFCLASS64
	binary.LittleEndian.PutUint16(hdr[18:20], machine)
	return hdr
}
