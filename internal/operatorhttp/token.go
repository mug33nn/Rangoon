package operatorhttp

import (
	"crypto/rand"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

func LoadOrCreateToken(stateDir string) (string, error) {
	path := filepath.Join(stateDir, "operator-token")
	if b, err := os.ReadFile(path); err == nil {
		token := strings.TrimSpace(string(b))
		if len(token) >= 32 {
			return token, nil
		}
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	token := fmt.Sprintf("%x", raw)
	if err := os.WriteFile(path, []byte(token+"\n"), 0o600); err != nil {
		return "", err
	}
	return token, nil
}

type PasswordAuth struct {
	hash []byte
}

func LoadPasswordAuth(stateDir string) (*PasswordAuth, error) {
	path := filepath.Join(stateDir, "operator-password.bcrypt")
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	hash := []byte(strings.TrimSpace(string(b)))
	if len(hash) == 0 {
		return nil, nil
	}
	return &PasswordAuth{hash: hash}, nil
}

func SetPasswordAuth(stateDir, password string) (*PasswordAuth, error) {
	if len(password) < 12 {
		return nil, fmt.Errorf("operator password must be at least 12 characters")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	path := filepath.Join(stateDir, "operator-password.bcrypt")
	if err := os.WriteFile(path, append(hash, '\n'), 0o600); err != nil {
		return nil, err
	}
	return &PasswordAuth{hash: hash}, nil
}

func (p *PasswordAuth) Verify(password string) bool {
	if p == nil || len(p.hash) == 0 {
		return false
	}
	return bcrypt.CompareHashAndPassword(p.hash, []byte(password)) == nil
}
