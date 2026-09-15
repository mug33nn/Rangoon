package generator

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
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

func TestBuildEnvironmentCGO(t *testing.T) {
	t.Run("linux disables cgo", func(t *testing.T) {
		env, err := buildEnvironment(Options{GOOS: "linux", GOARCH: "arm64"})
		if err != nil {
			t.Fatalf("buildEnvironment() failed: %v", err)
		}
		if got := envValueForTest(env, "CGO_ENABLED"); got != "0" {
			t.Fatalf("CGO_ENABLED = %q, want 0", got)
		}
	})

	t.Run("darwin behavior is explicit", func(t *testing.T) {
		t.Setenv("RANGOON_ALLOW_DARWIN_NO_CGO", "")
		t.Setenv("RANGOON_DARWIN_CC", "")
		t.Setenv("RANGOON_DARWIN_CXX", "")
		t.Setenv("RANGOON_DARWIN_ARM64_CC", "")
		t.Setenv("RANGOON_DARWIN_ARM64_CXX", "")
		t.Setenv("RANGOON_OSXCROSS_ROOT", "")
		t.Setenv("PATH", t.TempDir())
		env, err := buildEnvironment(Options{GOOS: "darwin", GOARCH: "arm64"})
		if runtime.GOOS == "darwin" {
			if err != nil {
				t.Fatalf("buildEnvironment() failed: %v", err)
			}
			if got := envValueForTest(env, "CGO_ENABLED"); got != "1" {
				t.Fatalf("CGO_ENABLED = %q, want 1", got)
			}
			return
		}
		if err == nil || !strings.Contains(err.Error(), "darwin cgo build") {
			t.Fatalf("buildEnvironment() error = %v, want darwin cgo build error", err)
		}
	})

	t.Run("darwin cross compiler enables cgo from linux", func(t *testing.T) {
		if runtime.GOOS == "darwin" {
			t.Skip("host darwin path does not need cross compiler")
		}
		t.Setenv("RANGOON_ALLOW_DARWIN_NO_CGO", "")
		t.Setenv("RANGOON_DARWIN_CC", "")
		t.Setenv("RANGOON_DARWIN_CXX", "")
		t.Setenv("RANGOON_DARWIN_ARM64_CC", "")
		t.Setenv("RANGOON_DARWIN_ARM64_CXX", "")
		t.Setenv("RANGOON_OSXCROSS_ROOT", "")
		binDir := t.TempDir()
		cc := filepath.Join(binDir, "oa64-clang")
		cxx := filepath.Join(binDir, "oa64-clang++")
		if err := os.WriteFile(cc, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(cxx, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))

		env, err := buildEnvironment(Options{GOOS: "darwin", GOARCH: "arm64"})
		if err != nil {
			t.Fatalf("buildEnvironment() failed: %v", err)
		}
		if got := envValueForTest(env, "CGO_ENABLED"); got != "1" {
			t.Fatalf("CGO_ENABLED = %q, want 1", got)
		}
		if got := envValueForTest(env, "CC"); got != cc {
			t.Fatalf("CC = %q, want %q", got, cc)
		}
		if got := envValueForTest(env, "CXX"); got != cxx {
			t.Fatalf("CXX = %q, want %q", got, cxx)
		}
	})
}

func envValueForTest(env []string, key string) string {
	prefix := key + "="
	for _, entry := range env {
		if strings.HasPrefix(entry, prefix) {
			return strings.TrimPrefix(entry, prefix)
		}
	}
	return ""
}
