package modules

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

type Manifest struct {
	Name        string   `json:"name"`
	Version     string   `json:"version"`
	Description string   `json:"description,omitempty"`
	OS          []string `json:"os,omitempty"`
	Arch        []string `json:"arch,omitempty"`
	Binary      string   `json:"binary"`
	SHA256      string   `json:"sha256"`
}

func LoadVerifiedManifest(manifestPath, signaturePath string, publicKey ed25519.PublicKey) (*Manifest, error) {
	body, err := os.ReadFile(manifestPath)
	if err != nil {
		return nil, err
	}
	sig, err := os.ReadFile(signaturePath)
	if err != nil {
		return nil, err
	}
	if !ed25519.Verify(publicKey, body, sig) {
		return nil, fmt.Errorf("module manifest signature verification failed")
	}
	var manifest Manifest
	if err := json.Unmarshal(body, &manifest); err != nil {
		return nil, err
	}
	if err := validateManifest(manifest); err != nil {
		return nil, err
	}
	binaryPath := filepath.Join(filepath.Dir(manifestPath), manifest.Binary)
	if err := verifySHA256(binaryPath, manifest.SHA256); err != nil {
		return nil, err
	}
	return &manifest, nil
}

func validateManifest(manifest Manifest) error {
	if manifest.Name == "" {
		return fmt.Errorf("module name is required")
	}
	if manifest.Version == "" {
		return fmt.Errorf("module version is required")
	}
	if manifest.Binary == "" {
		return fmt.Errorf("module binary is required")
	}
	if manifest.SHA256 == "" {
		return fmt.Errorf("module sha256 is required")
	}
	if len(manifest.OS) > 0 && !contains(manifest.OS, runtime.GOOS) {
		return fmt.Errorf("module does not support %s", runtime.GOOS)
	}
	if len(manifest.Arch) > 0 && !contains(manifest.Arch, runtime.GOARCH) {
		return fmt.Errorf("module does not support %s", runtime.GOARCH)
	}
	return nil
}

func verifySHA256(path, wantHex string) error {
	body, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	sum := sha256.Sum256(body)
	got := hex.EncodeToString(sum[:])
	if got != wantHex {
		return fmt.Errorf("sha256 mismatch for %s", path)
	}
	return nil
}

func contains(values []string, value string) bool {
	for _, v := range values {
		if v == value {
			return true
		}
	}
	return false
}
