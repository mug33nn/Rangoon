//go:build linux

package implant

import (
	"bytes"
	"debug/elf"
	"encoding/base64"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"rangoon/internal/protocol"
)

func TestELFExternalReferenceIgnoresMetadataSymbols(t *testing.T) {
	tests := []struct {
		name string
		sym  elf.Symbol
		want bool
	}{
		{
			name: "file symbol is metadata",
			sym: elf.Symbol{
				Name:    "test_bof.c",
				Section: elf.SHN_ABS,
				Info:    byte(elf.STB_LOCAL)<<4 | byte(elf.STT_FILE),
			},
		},
		{
			name: "section symbol is metadata",
			sym: elf.Symbol{
				Name:    ".text",
				Section: elf.SectionIndex(1),
				Info:    byte(elf.STB_LOCAL)<<4 | byte(elf.STT_SECTION),
			},
		},
		{
			name: "undefined global func is external",
			sym: elf.Symbol{
				Name:    "bof_output",
				Section: elf.SHN_UNDEF,
				Info:    byte(elf.STB_GLOBAL)<<4 | byte(elf.STT_FUNC),
			},
			want: true,
		},
		{
			name: "undefined weak object is external",
			sym: elf.Symbol{
				Name:    "__stack_chk_guard",
				Section: elf.SHN_UNDEF,
				Info:    byte(elf.STB_WEAK)<<4 | byte(elf.STT_OBJECT),
			},
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isELFExternalReference(tt.sym); got != tt.want {
				t.Fatalf("isELFExternalReference() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestLinuxBOFSampleRunsWithArgs(t *testing.T) {
	obj := readLinuxBOFObject(t)
	args := append([]byte("hello-from-test"), 0)

	got, err := executeELFObject(obj, args)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "hello from Rangoon ELF BOF") {
		t.Fatalf("missing hello line:\n%s", got)
	}
	if !strings.Contains(got, "hello-from-test") {
		t.Fatalf("missing args line:\n%s", got)
	}
}

func TestLinuxBOFDispatchPassesBase64Args(t *testing.T) {
	obj := readLinuxBOFObject(t)
	taskObj := base64.StdEncoding.EncodeToString(obj)
	taskArgs := base64.StdEncoding.EncodeToString([]byte("structured-ish"))

	got, err := dispatch(protocol.Task{ID: "test-bof", Cmd: "bof", Args: []string{taskObj, taskArgs}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "hello from Rangoon ELF BOF") {
		t.Fatalf("missing hello line:\n%s", got)
	}
	if !strings.Contains(got, "structured-ish") {
		t.Fatalf("missing args line:\n%s", got)
	}
}

func TestLinuxBOFRejectsWrongArchitecture(t *testing.T) {
	var path string
	var want string
	switch runtime.GOARCH {
	case "arm64":
		path = filepath.Join("..", "..", "bof", "linux", "ranpeas", "sysinfo.o")
		want = "object architecture amd64 does not match agent architecture arm64"
	case "amd64":
		path = filepath.Join("..", "..", "bof", "linux", "ranpeas", "sysinfo.arm64.o")
		want = "object architecture arm64 does not match agent architecture amd64"
	default:
		t.Skipf("no opposite-arch BOF fixture for GOARCH=%s", runtime.GOARCH)
	}

	obj, err := os.ReadFile(path)
	if err != nil {
		t.Skipf("fixture %s not built: %v", path, err)
	}
	_, err = executeELFObject(obj, nil)
	if err == nil {
		t.Fatal("expected wrong-architecture BOF to fail")
	}
	if !strings.Contains(err.Error(), want) {
		t.Fatalf("error = %q, want substring %q", err.Error(), want)
	}
}

func TestELFSymtabRawIndexAlignment(t *testing.T) {
	obj := readLinuxBOFObject(t)
	f, err := elf.NewFile(bytes.NewReader(obj))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	syms, err := f.Symbols()
	if err != nil {
		t.Fatal(err)
	}
	var sawSourceFile bool
	var goRawIndex uint64
	for i, sym := range syms {
		if sym.Name == "sample.c" {
			sawSourceFile = true
			if isELFExternalReference(sym) {
				t.Fatal("source file metadata was treated as an external reference")
			}
		}
		if sym.Name == "go" {
			goRawIndex = uint64(i + 1)
		}
	}
	if !sawSourceFile {
		t.Fatal("expected compiler source-file symbol in sample object")
	}
	if goRawIndex == 0 {
		t.Fatal("sample object does not export go")
	}

	for _, sec := range f.Sections {
		if sec.Type != elf.SHT_RELA {
			continue
		}
		for _, r := range parseRelas64(sec, f) {
			if r.sym == goRawIndex {
				t.Fatalf("unexpected relocation against go entry in %s", sec.Name)
			}
			if r.sym > uint64(len(syms)) {
				t.Fatalf("relocation in %s references raw symbol index %d beyond Symbols() length %d", sec.Name, r.sym, len(syms))
			}
		}
	}
}

func readLinuxBOFObject(t *testing.T) []byte {
	t.Helper()

	if runtime.GOARCH != "arm64" && runtime.GOARCH != "amd64" {
		t.Skipf("no BOF fixture for GOARCH=%s", runtime.GOARCH)
	}

	path := filepath.Join("..", "..", "bof", "linux", "sample.o")
	obj, err := os.ReadFile(path)
	if err != nil {
		t.Skipf("fixture %s not built: %v", path, err)
	}
	f, err := elf.NewFile(bytes.NewReader(obj))
	if err != nil {
		t.Fatalf("parse fixture %s: %v", path, err)
	}
	defer f.Close()
	if runtime.GOARCH == "arm64" && f.Machine != elf.EM_AARCH64 {
		t.Skipf("fixture %s is %s, not arm64", path, f.Machine)
	}
	if runtime.GOARCH == "amd64" && f.Machine != elf.EM_X86_64 {
		t.Skipf("fixture %s is %s, not amd64", path, f.Machine)
	}
	return obj
}
