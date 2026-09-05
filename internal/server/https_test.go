package server

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"rangoon/internal/transport"
)

func TestBeaconHandlerAcceptsDefaultAndLegacyPaths(t *testing.T) {
	handler := New("test-psk").BeaconHandler()
	for _, path := range []string{transport.DefaultHTTPSAgentPath, transport.LegacyHTTPSBeaconPath} {
		req := httptest.NewRequest(http.MethodPost, path+"?protocol=1&agent_version=0.7", bytes.NewBufferString(`{"type":"unknown"}`))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status = %d body=%s", path, rec.Code, rec.Body.String())
		}
	}
}

func TestBeaconHandlerRejectsUnsupportedProtocolQuery(t *testing.T) {
	handler := New("test-psk").BeaconHandler()
	req := httptest.NewRequest(http.MethodPost, transport.DefaultHTTPSAgentPath+"?protocol=999", bytes.NewBufferString(`{"type":"unknown"}`))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusUpgradeRequired {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
}
