package server

import (
	"crypto/x509"
	"encoding/pem"
	"net"
	"testing"
)

func TestLoadOrCreateCertWithHostsAddsSANs(t *testing.T) {
	cert, err := LoadOrCreateCertWithHosts(t.TempDir(), []string{"192.168.0.204", "rangoon.lab"}, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(cert.Certificate) == 0 {
		t.Fatal("no certificate DER")
	}
	parsed, err := x509.ParseCertificate(cert.Certificate[0])
	if err != nil {
		t.Fatal(err)
	}
	if err := parsed.VerifyHostname("192.168.0.204"); err != nil {
		t.Fatalf("IP SAN missing: %v", err)
	}
	if err := parsed.VerifyHostname("rangoon.lab"); err != nil {
		t.Fatalf("DNS SAN missing: %v", err)
	}
	if !hasIP(parsed.IPAddresses, "127.0.0.1") {
		t.Fatal("default loopback SAN missing")
	}
}

func TestLoadOrCreateAgentMTLSBundleCreatesClientAuthCert(t *testing.T) {
	bundle, err := LoadOrCreateAgentMTLSBundle(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM([]byte(bundle.CACertPEM)) {
		t.Fatal("agent CA PEM did not parse")
	}
	block, _ := pem.Decode([]byte(bundle.ClientCertPEM))
	if block == nil {
		t.Fatal("client cert PEM did not parse")
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cert.Verify(x509.VerifyOptions{
		Roots:     roots,
		KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
	}); err != nil {
		t.Fatalf("client cert did not verify for client auth: %v", err)
	}
}

func hasIP(ips []net.IP, want string) bool {
	for _, ip := range ips {
		if ip.String() == want {
			return true
		}
	}
	return false
}
