package server

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"time"
)

const (
	agentCAFile     = "agent-ca.crt"
	agentCAKeyFile  = "agent-ca.key"
	agentCertFile   = "agent-client.crt"
	agentKeyFile    = "agent-client.key"
	agentCommonName = "rangoon-authorized-lab-agent"
)

type AgentMTLSBundle struct {
	ServerCertPEM string `json:"server_cert_pem"`
	CACertPEM     string `json:"ca_cert_pem"`
	ClientCertPEM string `json:"client_cert_pem"`
	ClientKeyPEM  string `json:"client_key_pem"`
}

func LoadAgentMTLSCAPool(dir string) (*x509.CertPool, error) {
	bundle, err := LoadOrCreateAgentMTLSBundle(dir)
	if err != nil {
		return nil, err
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM([]byte(bundle.CACertPEM)) {
		return nil, fmt.Errorf("agent mTLS CA PEM is invalid")
	}
	return pool, nil
}

func LoadOrCreateAgentMTLSBundle(dir string) (*AgentMTLSBundle, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	caCertPath := filepath.Join(dir, agentCAFile)
	caKeyPath := filepath.Join(dir, agentCAKeyFile)
	clientCertPath := filepath.Join(dir, agentCertFile)
	clientKeyPath := filepath.Join(dir, agentKeyFile)
	serverCertPath := filepath.Join(dir, "server.crt")

	if filesExist(caCertPath, caKeyPath, clientCertPath, clientKeyPath) {
		return readAgentMTLSBundle(serverCertPath, caCertPath, clientCertPath, clientKeyPath)
	}

	caCertPEM, caKeyPEM, caCert, caKey, err := createAgentCA()
	if err != nil {
		return nil, err
	}
	clientCertPEM, clientKeyPEM, err := createAgentClientCert(caCert, caKey)
	if err != nil {
		return nil, err
	}

	if err := os.WriteFile(caCertPath, caCertPEM, 0o600); err != nil {
		return nil, err
	}
	if err := os.WriteFile(caKeyPath, caKeyPEM, 0o600); err != nil {
		return nil, err
	}
	if err := os.WriteFile(clientCertPath, clientCertPEM, 0o600); err != nil {
		return nil, err
	}
	if err := os.WriteFile(clientKeyPath, clientKeyPEM, 0o600); err != nil {
		return nil, err
	}
	return &AgentMTLSBundle{
		ServerCertPEM: string(readOptionalFile(serverCertPath)),
		CACertPEM:     string(caCertPEM),
		ClientCertPEM: string(clientCertPEM),
		ClientKeyPEM:  string(clientKeyPEM),
	}, nil
}

func readAgentMTLSBundle(serverCertPath, caCertPath, clientCertPath, clientKeyPath string) (*AgentMTLSBundle, error) {
	caCertPEM, err := os.ReadFile(caCertPath)
	if err != nil {
		return nil, err
	}
	clientCertPEM, err := os.ReadFile(clientCertPath)
	if err != nil {
		return nil, err
	}
	clientKeyPEM, err := os.ReadFile(clientKeyPath)
	if err != nil {
		return nil, err
	}
	return &AgentMTLSBundle{
		ServerCertPEM: string(readOptionalFile(serverCertPath)),
		CACertPEM:     string(caCertPEM),
		ClientCertPEM: string(clientCertPEM),
		ClientKeyPEM:  string(clientKeyPEM),
	}, nil
}

func readOptionalFile(path string) []byte {
	b, _ := os.ReadFile(path)
	return b
}

func filesExist(paths ...string) bool {
	for _, path := range paths {
		if _, err := os.Stat(path); err != nil {
			return false
		}
	}
	return true
}

func createAgentCA() ([]byte, []byte, *x509.Certificate, *ecdsa.PrivateKey, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	serial, err := rand.Int(rand.Reader, big.NewInt(1<<62))
	if err != nil {
		return nil, nil, nil, nil, err
	}
	tmpl := &x509.Certificate{
		SerialNumber:          serial,
		Subject:               pkix.Name{CommonName: "rangoon-agent-ca"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().AddDate(10, 0, 0),
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign | x509.KeyUsageDigitalSignature,
		IsCA:                  true,
		BasicConstraintsValid: true,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	keyDER, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})
	parsed, err := x509.ParseCertificate(der)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	return certPEM, keyPEM, parsed, key, nil
}

func createAgentClientCert(caCert *x509.Certificate, caKey *ecdsa.PrivateKey) ([]byte, []byte, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, nil, err
	}
	serial, err := rand.Int(rand.Reader, big.NewInt(1<<62))
	if err != nil {
		return nil, nil, err
	}
	tmpl := &x509.Certificate{
		SerialNumber: serial,
		Subject:      pkix.Name{CommonName: agentCommonName},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().AddDate(1, 0, 0),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, caCert, &key.PublicKey, caKey)
	if err != nil {
		return nil, nil, err
	}
	keyDER, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		return nil, nil, err
	}
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}),
		pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER}),
		nil
}
