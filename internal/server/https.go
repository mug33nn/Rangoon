package server

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"rangoon/internal/protocol"
	"rangoon/internal/transport"
)

func marshal(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}

func unmarshalStrict(b []byte, v any) error {
	dec := json.NewDecoder(bytes.NewReader(b))
	return dec.Decode(v)
}

// LoadOrCreateState returns the PSK, persisting a random one on first run.
func LoadOrCreateState(dir string) (string, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	pskPath := filepath.Join(dir, "psk")

	if b, err := os.ReadFile(pskPath); err == nil && len(b) >= 32 {
		return string(b), nil
	}

	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	psk := fmt.Sprintf("%x", raw)
	if err := os.WriteFile(pskPath, []byte(psk), 0o600); err != nil {
		return "", err
	}
	return psk, nil
}

// LoadOrCreateCert generates a self-signed TLS certificate on first run.
func LoadOrCreateCert(dir string) (tls.Certificate, error) {
	return LoadOrCreateCertWithHosts(dir, nil, false)
}

// LoadOrCreateCertWithHosts generates a self-signed TLS certificate on first
// run. If rotate is true, it overwrites the existing cert/key with SANs for the
// provided hosts.
func LoadOrCreateCertWithHosts(dir string, hosts []string, rotate bool) (tls.Certificate, error) {
	certPath := filepath.Join(dir, "server.crt")
	keyPath := filepath.Join(dir, "server.key")

	if _, err := os.Stat(certPath); err == nil && !rotate {
		return tls.LoadX509KeyPair(certPath, keyPath)
	}

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return tls.Certificate{}, err
	}

	serial, _ := rand.Int(rand.Reader, big.NewInt(1<<62))
	dnsNames, ipAddresses := certHosts(hosts)
	tmpl := &x509.Certificate{
		SerialNumber:          serial,
		Subject:               pkix.Name{CommonName: "rangoon"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().AddDate(10, 0, 0),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
		IsCA:                  true,
		BasicConstraintsValid: true,
		DNSNames:              dnsNames,
		IPAddresses:           ipAddresses,
	}

	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		return tls.Certificate{}, err
	}
	keyDER, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		return tls.Certificate{}, err
	}

	if err := os.WriteFile(certPath, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o600); err != nil {
		return tls.Certificate{}, err
	}
	if err := os.WriteFile(keyPath, pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER}), 0o600); err != nil {
		return tls.Certificate{}, err
	}
	return tls.X509KeyPair(
		pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}),
		pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER}),
	)
}

func certHosts(hosts []string) ([]string, []net.IP) {
	seenDNS := map[string]bool{"localhost": true}
	seenIP := map[string]bool{"127.0.0.1": true, "::1": true}
	dnsNames := []string{"localhost"}
	ipAddresses := []net.IP{net.ParseIP("127.0.0.1"), net.ParseIP("::1")}
	for _, host := range hosts {
		host = strings.TrimSpace(host)
		if host == "" {
			continue
		}
		if ip := net.ParseIP(host); ip != nil {
			key := ip.String()
			if !seenIP[key] {
				seenIP[key] = true
				ipAddresses = append(ipAddresses, ip)
			}
			continue
		}
		if !seenDNS[host] {
			seenDNS[host] = true
			dnsNames = append(dnsNames, host)
		}
	}
	return dnsNames, ipAddresses
}

// Serve runs the HTTPS beacon listener until the process exits.
func (s *Server) Serve(addr, stateDir string, ready chan<- error) error {
	return s.ServeWithTLSHosts(addr, stateDir, nil, false, ready)
}

// ServeWithTLSHosts runs the HTTPS beacon listener with configurable TLS SANs.
func (s *Server) ServeWithTLSHosts(addr, stateDir string, tlsHosts []string, rotateTLS bool, ready chan<- error) error {
	return s.ServeWithTLSHostsContext(context.Background(), addr, stateDir, tlsHosts, rotateTLS, ready)
}

// ServeWithTLSHostsContext runs the HTTPS beacon listener until the context is
// canceled or the listener fails.
func (s *Server) ServeWithTLSHostsContext(ctx context.Context, addr, stateDir string, tlsHosts []string, rotateTLS bool, ready chan<- error) error {
	cert, err := LoadOrCreateCertWithHosts(stateDir, tlsHosts, rotateTLS)
	if err != nil {
		if ready != nil {
			ready <- err
		}
		return err
	}

	srv := &http.Server{
		Addr:    addr,
		Handler: s.BeaconHandler(),
		TLSConfig: &tls.Config{
			Certificates: []tls.Certificate{cert},
			MinVersion:   tls.VersionTLS13,
		},
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()

	ln, err := tls.Listen("tcp", addr, srv.TLSConfig)
	if err != nil {
		if ready != nil {
			ready <- err
		}
		return err
	}
	if ready != nil {
		ready <- nil
	}
	err = srv.Serve(ln)
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

func (s *Server) BeaconHandler() http.Handler {
	mux := http.NewServeMux()
	handleBeacon := func(w http.ResponseWriter, r *http.Request) {
		if err := transport.ValidateAgentQuery(r.URL.Query()); err != nil {
			http.Error(w, err.Error(), http.StatusUpgradeRequired)
			return
		}
		var env protocol.Envelope
		if err := json.NewDecoder(r.Body).Decode(&env); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}

		resp := s.HandleEnvelope(&env)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}
	mux.HandleFunc("POST "+transport.DefaultHTTPSAgentPath, handleBeacon)
	mux.HandleFunc("POST "+transport.LegacyHTTPSBeaconPath, handleBeacon)
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "ok")
	})
	return mux
}

func (s *Server) HandleEnvelope(env *protocol.Envelope) *protocol.Envelope {
	var resp *protocol.Envelope
	var err error

	switch env.Type {
	case "init":
		resp, err = s.HandleInit(env)
	case "msg":
		resp, err = s.HandleMsg(env)
	default:
		resp = &protocol.Envelope{Type: "error", Err: "unknown type"}
	}

	if err != nil {
		resp = &protocol.Envelope{Type: "error", Err: err.Error()}
	}
	if resp == nil {
		resp = &protocol.Envelope{Type: "error", Err: "internal"}
	}
	return resp
}

func (s *Server) HandleEnvelopeForListener(listenerName, listenerType string, env *protocol.Envelope) *protocol.Envelope {
	resp := s.HandleEnvelope(env)
	sessionID := env.SessionID
	if sessionID == "" && resp != nil {
		sessionID = resp.SessionID
	}
	s.SetSessionListener(sessionID, listenerName, listenerType)
	return resp
}
