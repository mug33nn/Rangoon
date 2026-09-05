package modules

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

func TestLoadVerifiedManifest(t *testing.T) {
	dir := t.TempDir()
	binary := []byte("module")
	binaryPath := filepath.Join(dir, "mod.bin")
	if err := os.WriteFile(binaryPath, binary, 0o600); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(binary)
	manifest := []byte(`{"name":"inventory","version":"1.0.0","binary":"mod.bin","sha256":"` + hex.EncodeToString(sum[:]) + `"}`)
	manifestPath := filepath.Join(dir, "module.json")
	if err := os.WriteFile(manifestPath, manifest, 0o600); err != nil {
		t.Fatal(err)
	}
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	sigPath := filepath.Join(dir, "module.json.sig")
	if err := os.WriteFile(sigPath, ed25519.Sign(priv, manifest), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := LoadVerifiedManifest(manifestPath, sigPath, pub)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "inventory" {
		t.Fatalf("name = %q", got.Name)
	}
}
