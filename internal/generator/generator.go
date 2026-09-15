package generator

import (
	"encoding/base64"
	"fmt"
	"net"
	neturl "net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"rangoon/internal/protocol"
	"rangoon/internal/transport"
)

type Options struct {
	GOOS              string
	GOARCH            string
	Sleep             string
	Jitter            string
	URL               string
	OutDir            string
	OutputName        string
	PSK               string
	ListenAddr        string
	TransportType     string
	ServerCertPEM     string
	ClientCertPEM     string
	ClientKeyPEM      string
	MythicPayloadUUID string
	// MythicCryptoType/MythicEncKey enable aes256_hmac agent crypto in
	// mythic-http mode. Empty type keeps the plaintext MVP. Unused by
	// native transports.
	MythicCryptoType string
	MythicEncKey     string
}

type Result struct {
	Path     string
	GOOS     string
	GOARCH   string
	Sleep    string
	Jitter   string
	URL      string
	Warnings []string
}

func Defaults(listenAddr, psk string) Options {
	return Options{
		GOOS:          runtime.GOOS,
		GOARCH:        runtime.GOARCH,
		Sleep:         "10",
		Jitter:        "20",
		URL:           "https://" + listenAddr,
		OutDir:        "out",
		PSK:           psk,
		ListenAddr:    listenAddr,
		TransportType: "https-beacon",
	}
}

func Build(opts Options) (Result, error) {
	if opts.GOOS == "" {
		opts.GOOS = runtime.GOOS
	}
	if opts.GOARCH == "" {
		opts.GOARCH = runtime.GOARCH
	}
	if opts.Sleep == "" {
		opts.Sleep = "10"
	}
	if opts.Jitter == "" {
		opts.Jitter = "20"
	}
	if opts.URL == "" {
		opts.URL = "https://" + opts.ListenAddr
	}
	if opts.OutDir == "" {
		opts.OutDir = "out"
	}
	if opts.OutputName == "" {
		opts.OutputName = fmt.Sprintf("rangoon-%s-%s", opts.GOOS, opts.GOARCH)
	} else {
		opts.OutputName = sanitizeOutputName(opts.OutputName)
		if opts.OutputName == "" {
			return Result{}, fmt.Errorf("payload name has no usable filename characters")
		}
	}
	if opts.TransportType == "" {
		opts.TransportType = "https-beacon"
	}
	if transport.UsesAgentQuery(opts.TransportType) {
		u, err := transport.URLWithAgentQuery(opts.URL)
		if err != nil {
			return Result{}, err
		}
		opts.URL = u
	}

	if _, err := os.Stat("go.mod"); err != nil {
		return Result{}, fmt.Errorf("generate must run from the Rangoon repo root (go.mod not found)")
	}

	ldflags := fmt.Sprintf(
		`-s -w -X rangoon/internal/config.ServerURL=%s -X rangoon/internal/config.PSK=%s -X rangoon/internal/config.Transport=%s -X rangoon/internal/config.ClientCertB64=%s -X rangoon/internal/config.ClientKeyB64=%s -X rangoon/internal/config.ServerCAB64=%s -X rangoon/internal/config.SleepStr=%s -X rangoon/internal/config.JitterStr=%s -X rangoon/internal/config.MythicPayloadUUID=%s -X rangoon/internal/config.MythicCryptoType=%s -X rangoon/internal/config.MythicEncKey=%s -X rangoon/internal/config.Version=%s`,
		opts.URL,
		opts.PSK,
		opts.TransportType,
		base64.StdEncoding.EncodeToString([]byte(opts.ClientCertPEM)),
		base64.StdEncoding.EncodeToString([]byte(opts.ClientKeyPEM)),
		base64.StdEncoding.EncodeToString([]byte(opts.ServerCertPEM)),
		opts.Sleep,
		opts.Jitter,
		opts.MythicPayloadUUID,
		opts.MythicCryptoType,
		opts.MythicEncKey,
		protocol.AgentVersion)

	if err := os.MkdirAll(opts.OutDir, 0o755); err != nil {
		return Result{}, fmt.Errorf("output dir failed: %w", err)
	}
	out := filepath.Join(opts.OutDir, opts.OutputName)

	build := exec.Command("go", "build", "-trimpath", "-ldflags", ldflags, "-o", out, "./cmd/rangoon-implant")
	buildEnv, err := buildEnvironment(opts)
	if err != nil {
		return Result{}, err
	}
	build.Env = buildEnv
	outBytes, err := build.CombinedOutput()
	if err != nil {
		return Result{}, fmt.Errorf("build failed: %w\n%s", err, outBytes)
	}
	return Result{
		Path:     out,
		GOOS:     opts.GOOS,
		GOARCH:   opts.GOARCH,
		Sleep:    opts.Sleep,
		Jitter:   opts.Jitter,
		URL:      opts.URL,
		Warnings: Warnings(opts.ListenAddr, opts.URL),
	}, nil
}

func buildEnvironment(opts Options) ([]string, error) {
	env := os.Environ()
	env = setEnv(env, "GOOS", opts.GOOS)
	env = setEnv(env, "GOARCH", opts.GOARCH)

	switch opts.GOOS {
	case "darwin":
		// macOS BOF/Mach-O/dylib/wasm/rinject support lives behind the
		// darwin+cgo build tags. A normal Linux-hosted cross-compile would
		// otherwise succeed as darwin,!cgo and produce a payload where those
		// commands only return safe stub errors.
		if runtime.GOOS == "darwin" {
			env = setEnv(env, "CGO_ENABLED", "1")
		} else if crossEnv, ok := darwinCrossCompilerEnv(env, opts.GOARCH); ok {
			env = crossEnv
			env = setEnv(env, "CGO_ENABLED", "1")
		} else if os.Getenv("RANGOON_ALLOW_DARWIN_NO_CGO") == "1" {
			env = setEnv(env, "CGO_ENABLED", "0")
		} else {
			return nil, fmt.Errorf("macOS payloads require a darwin cgo build for BOF/Mach-O/dylib/wasm/rinject support; this builder is running on %s and no Darwin cross-compiler was found. Install osxcross or set RANGOON_DARWIN_CC/RANGOON_DARWIN_CXX, or set RANGOON_ALLOW_DARWIN_NO_CGO=1 to intentionally build a basic macOS payload without those native module runners", runtime.GOOS)
		}
	case "linux":
		// Linux BOF support is pure Go. Keeping cgo off also makes cross-builds
		// deterministic from macOS.
		env = setEnv(env, "CGO_ENABLED", "0")
	}

	return env, nil
}

func darwinCrossCompilerEnv(env []string, goarch string) ([]string, bool) {
	cc, cxx := darwinCompilerFromEnv(goarch)
	if cc == "" {
		var names []string
		switch goarch {
		case "arm64":
			names = []string{"oa64-clang", "arm64-apple-darwin-clang"}
		case "amd64":
			names = []string{"o64-clang", "x86_64-apple-darwin-clang"}
		default:
			return env, false
		}
		cc = lookPathInEnv(env, names...)
		if cc != "" {
			cxx = cc + "++"
			if _, err := os.Stat(cxx); err != nil {
				cxx = strings.TrimSuffix(cc, "clang") + "clang++"
			}
		}
	}
	if cc == "" {
		cc, cxx = darwinCompilerFromOSXCrossRoot(goarch)
		if cc != "" {
			env = prependPath(env, filepath.Dir(cc))
		}
	}
	if cc == "" {
		return env, false
	}
	if cxx == "" {
		cxx = cc + "++"
	}
	env = setEnv(env, "CC", cc)
	env = setEnv(env, "CXX", cxx)
	return env, true
}

func darwinCompilerFromEnv(goarch string) (string, string) {
	archKey := strings.ToUpper(goarch)
	archKey = strings.ReplaceAll(archKey, "AMD64", "X86_64")
	cc := firstNonEmpty(
		os.Getenv("RANGOON_DARWIN_"+archKey+"_CC"),
		os.Getenv("RANGOON_DARWIN_CC"),
	)
	cxx := firstNonEmpty(
		os.Getenv("RANGOON_DARWIN_"+archKey+"_CXX"),
		os.Getenv("RANGOON_DARWIN_CXX"),
	)
	return cc, cxx
}

func darwinCompilerFromOSXCrossRoot(goarch string) (string, string) {
	root := strings.TrimSpace(os.Getenv("RANGOON_OSXCROSS_ROOT"))
	if root == "" {
		return "", ""
	}
	var clang string
	switch goarch {
	case "arm64":
		clang = "oa64-clang"
	case "amd64":
		clang = "o64-clang"
	default:
		return "", ""
	}
	cc := filepath.Join(root, "target", "bin", clang)
	if info, err := os.Stat(cc); err != nil || info.IsDir() {
		return "", ""
	}
	return cc, cc + "++"
}

func lookPathInEnv(env []string, names ...string) string {
	pathValue := envValue(env, "PATH")
	if pathValue == "" {
		return ""
	}
	for _, dir := range filepath.SplitList(pathValue) {
		for _, name := range names {
			candidate := filepath.Join(dir, name)
			info, err := os.Stat(candidate)
			if err == nil && !info.IsDir() && info.Mode()&0o111 != 0 {
				return candidate
			}
		}
	}
	return ""
}

func prependPath(env []string, dir string) []string {
	pathValue := envValue(env, "PATH")
	if pathValue == "" {
		return setEnv(env, "PATH", dir)
	}
	return setEnv(env, "PATH", dir+string(os.PathListSeparator)+pathValue)
}

func envValue(env []string, key string) string {
	prefix := key + "="
	for _, entry := range env {
		if strings.HasPrefix(entry, prefix) {
			return strings.TrimPrefix(entry, prefix)
		}
	}
	return ""
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func setEnv(env []string, key, value string) []string {
	prefix := key + "="
	for i, entry := range env {
		if strings.HasPrefix(entry, prefix) {
			env[i] = prefix + value
			return env
		}
	}
	return append(env, prefix+value)
}

func sanitizeOutputName(name string) string {
	name = filepath.Base(strings.TrimSpace(name))
	name = strings.Trim(name, ". ")
	if name == "" {
		return ""
	}
	var b strings.Builder
	b.Grow(len(name))
	lastDash := false
	for _, r := range name {
		ok := r >= 'a' && r <= 'z' ||
			r >= 'A' && r <= 'Z' ||
			r >= '0' && r <= '9' ||
			r == '.' || r == '_' || r == '-'
		if ok {
			b.WriteRune(r)
			lastDash = false
			continue
		}
		if !lastDash {
			b.WriteByte('-')
			lastDash = true
		}
	}
	return strings.Trim(b.String(), ".- ")
}

func Warnings(listenAddr, rawURL string) []string {
	listenHost, _, err := net.SplitHostPort(listenAddr)
	if err != nil {
		return nil
	}
	parsed, err := neturl.Parse(rawURL)
	if err != nil {
		return nil
	}
	targetHost := parsed.Hostname()

	var warnings []string
	if isLoopbackName(listenHost) && !isLoopbackName(targetHost) {
		warnings = append(warnings,
			fmt.Sprintf("server is listening on %s, but payload URL targets %s; remote hosts cannot reach a loopback-only listener", listenAddr, rawURL),
			"use -addr 0.0.0.0:8443 for a private lab listener reachable from a VM",
		)
	}
	if listenHost == "0.0.0.0" && targetHost == "0.0.0.0" {
		warnings = append(warnings, "0.0.0.0 is a bind address, not a connectable payload URL; use the server host's LAN IP or DNS name")
	}
	return warnings
}

func isLoopbackName(host string) bool {
	switch strings.ToLower(host) {
	case "localhost", "127.0.0.1", "::1":
		return true
	default:
		return false
	}
}
