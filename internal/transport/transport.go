package transport

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net/http"
	neturl "net/url"

	"rangoon/internal/protocol"
)

const (
	TypeHTTPSBeacon     = "https-beacon"
	TypeHTTPSMTLSBeacon = "https-mtls-beacon"
	TypeWebSocketTLS    = "websocket-tls"
	TypeQUIC            = "quic"
	TypeTCPBeacon       = "tcp-beacon"
	TypeMythicHTTP      = "mythic-http"

	DefaultHTTPSAgentPath     = "/api/v1/agent/checkin"
	DefaultWebSocketAgentPath = "/api/v1/agent/stream"
	LegacyHTTPSBeaconPath     = "/beacon"
	LegacyWebSocketPath       = "/ws"
)

type Config struct {
	Name       string
	Type       string
	BindAddr   string
	PublicURL  string
	Path       string
	Handler    http.Handler
	Envelope   func(*protocol.Envelope) *protocol.Envelope
	StateDir   string
	TLSHosts   []string
	RotateTLS  bool
	ClientAuth tls.ClientAuthType
	ClientCAs  *x509.CertPool
}

type Listener interface {
	Type() string
	Start(ctx context.Context, ready chan<- error)
	Done() <-chan struct{}
	Err() error
}

func NormalizeType(transportType string) string {
	if transportType == "" {
		return TypeHTTPSBeacon
	}
	if transportType == "tcp" {
		return TypeTCPBeacon
	}
	return transportType
}

func DefaultPath(transportType string) string {
	switch NormalizeType(transportType) {
	case TypeWebSocketTLS:
		return DefaultWebSocketAgentPath
	case TypeQUIC, TypeTCPBeacon:
		return ""
	default:
		return DefaultHTTPSAgentPath
	}
}

func LegacyPaths(transportType string) []string {
	switch NormalizeType(transportType) {
	case TypeWebSocketTLS:
		return []string{LegacyWebSocketPath}
	case TypeHTTPSBeacon, TypeHTTPSMTLSBeacon:
		return []string{LegacyHTTPSBeaconPath}
	default:
		return nil
	}
}

func PathsWithLegacy(transportType, configuredPath string) []string {
	seen := make(map[string]bool)
	var out []string
	for _, path := range append([]string{configuredPath}, LegacyPaths(transportType)...) {
		if path == "" || seen[path] {
			continue
		}
		seen[path] = true
		out = append(out, path)
	}
	return out
}

func PathFromPublicURL(transportType, publicURL string) (string, error) {
	defaultPath := DefaultPath(transportType)
	if defaultPath == "" {
		return "", nil
	}
	parsed, err := neturl.Parse(publicURL)
	if err != nil {
		return "", fmt.Errorf("bad public URL: %w", err)
	}
	if parsed.Path == "" || parsed.Path == "/" {
		return defaultPath, nil
	}
	if parsed.Path[0] != '/' {
		return "", fmt.Errorf("public URL path must start with /")
	}
	return parsed.Path, nil
}

func URLWithAgentQuery(rawURL string) (string, error) {
	parsed, err := neturl.Parse(rawURL)
	if err != nil {
		return "", fmt.Errorf("bad public URL: %w", err)
	}
	query := parsed.Query()
	query.Set("protocol", protocol.TransportProtocolVersion)
	query.Set("agent_version", protocol.AgentVersion)
	parsed.RawQuery = query.Encode()
	return parsed.String(), nil
}

func UsesAgentQuery(transportType string) bool {
	switch NormalizeType(transportType) {
	case TypeHTTPSBeacon, TypeHTTPSMTLSBeacon, TypeWebSocketTLS:
		return true
	default:
		return false
	}
}

func ValidateAgentQuery(values neturl.Values) error {
	got := values.Get("protocol")
	if got != "" && got != protocol.TransportProtocolVersion {
		return fmt.Errorf("unsupported protocol version %q", got)
	}
	return nil
}
