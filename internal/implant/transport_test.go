package implant

import (
	neturl "net/url"
	"testing"

	"rangoon/internal/transport"
)

func TestHTTPEndpointDefaultsToAgentCheckin(t *testing.T) {
	a := &agent{url: "https://127.0.0.1:8443"}
	assertEndpoint(t, a.httpEndpoint(), transport.DefaultHTTPSAgentPath)
}

func TestHTTPEndpointKeepsCustomPath(t *testing.T) {
	a := &agent{url: "https://127.0.0.1:8443/lab"}
	assertEndpoint(t, a.httpEndpoint(), "/lab")
}

func assertEndpoint(t *testing.T, rawURL, wantPath string) {
	t.Helper()
	parsed, err := neturl.Parse(rawURL)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Path != wantPath {
		t.Fatalf("path = %q, want %q", parsed.Path, wantPath)
	}
	query := parsed.Query()
	if query.Get("protocol") != "1" {
		t.Fatalf("protocol = %q", query.Get("protocol"))
	}
	if query.Get("agent_version") == "" {
		t.Fatal("agent_version missing")
	}
}
