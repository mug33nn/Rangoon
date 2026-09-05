package transport

import (
	neturl "net/url"
	"testing"
)

func TestPathFromPublicURLDefaults(t *testing.T) {
	cases := []struct {
		name          string
		transportType string
		publicURL     string
		want          string
	}{
		{"https default", TypeHTTPSBeacon, "https://127.0.0.1:8443", DefaultHTTPSAgentPath},
		{"mtls default", TypeHTTPSMTLSBeacon, "https://127.0.0.1:8444", DefaultHTTPSAgentPath},
		{"ws default", TypeWebSocketTLS, "wss://127.0.0.1:8445", DefaultWebSocketAgentPath},
		{"quic no path", TypeQUIC, "quic://127.0.0.1:8446", ""},
		{"tcp no path", TypeTCPBeacon, "tcp://127.0.0.1:8447", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := PathFromPublicURL(tc.transportType, tc.publicURL)
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("path = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestPathFromPublicURLCustom(t *testing.T) {
	got, err := PathFromPublicURL(TypeHTTPSBeacon, "https://127.0.0.1:8443/lab")
	if err != nil {
		t.Fatal(err)
	}
	if got != "/lab" {
		t.Fatalf("path = %q", got)
	}
}

func TestURLWithAgentQueryAddsRealParameters(t *testing.T) {
	got, err := URLWithAgentQuery("https://127.0.0.1:8443/lab?x=1")
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := neturl.Parse(got)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Path != "/lab" {
		t.Fatalf("path = %q", parsed.Path)
	}
	query := parsed.Query()
	if query.Get("x") != "1" {
		t.Fatalf("existing query removed: %q", parsed.RawQuery)
	}
	if query.Get("protocol") != "1" {
		t.Fatalf("protocol = %q", query.Get("protocol"))
	}
	if query.Get("agent_version") == "" {
		t.Fatal("agent_version missing")
	}
}

func TestUsesAgentQuery(t *testing.T) {
	if !UsesAgentQuery(TypeHTTPSBeacon) || !UsesAgentQuery(TypeHTTPSMTLSBeacon) || !UsesAgentQuery(TypeWebSocketTLS) {
		t.Fatal("HTTP/WebSocket transports should use agent query parameters")
	}
	if UsesAgentQuery(TypeQUIC) || UsesAgentQuery(TypeTCPBeacon) {
		t.Fatal("QUIC/TCP transports should not use HTTP query parameters")
	}
}

func TestValidateAgentQueryRejectsUnsupportedProtocol(t *testing.T) {
	values := neturl.Values{"protocol": []string{"999"}}
	if err := ValidateAgentQuery(values); err == nil {
		t.Fatal("expected unsupported protocol error")
	}
}

func TestPathsWithLegacyDeduplicates(t *testing.T) {
	got := PathsWithLegacy(TypeHTTPSBeacon, LegacyHTTPSBeaconPath)
	if len(got) != 1 || got[0] != LegacyHTTPSBeaconPath {
		t.Fatalf("paths = %#v", got)
	}
}
