package operatorhttp

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"rangoon/internal/operatorapi"
)

type fakeService struct{}

func (fakeService) PSK() string                { return "psk" }
func (fakeService) ListenerAddr() string       { return "127.0.0.1:8443" }
func (fakeService) Health() operatorapi.Health { return operatorapi.Health{Status: "ok"} }
func (fakeService) Sessions() []operatorapi.Session {
	return []operatorapi.Session{{ID: "s1", Live: true}}
}
func (fakeService) History() []operatorapi.Session                   { return nil }
func (fakeService) Get(string) *operatorapi.Session                  { return nil }
func (fakeService) Enqueue(string, string, []string) (string, error) { return "t1", nil }
func (fakeService) EnqueueWithTTL(string, string, []string, time.Duration) (string, error) {
	return "t1", nil
}
func (fakeService) TaskLog(string) []operatorapi.Task        { return nil }
func (fakeService) Results(string) []operatorapi.ResultEvent { return nil }
func (fakeService) TerminalLog(string) []operatorapi.OperatorCommandEvent {
	return nil
}
func (fakeService) CancelTask(string, string) error { return nil }
func (fakeService) SetTaskOperator(string, string, string) error {
	return nil
}
func (fakeService) Outstanding(string) int                 { return 0 }
func (fakeService) StartSocks(string, int) (string, error) { return "127.0.0.1:1080", nil }
func (fakeService) StopSocks() bool                        { return true }
func (fakeService) Proxies() []operatorapi.ProxyPivot      { return nil }
func (fakeService) Autorun() []string                      { return nil }
func (fakeService) SetAutorun([]string)                    {}
func (fakeService) SetSessionNote(string, string) error    { return nil }
func (fakeService) SetSessionTags(string, []string) error  { return nil }
func (fakeService) RemoveSession(string) error             { return nil }
func (fakeService) LogOperatorCommand(operatorapi.OperatorCommandEvent) {
}
func (fakeService) QueueDownload(string, string, string) (operatorapi.DownloadRecord, error) {
	return operatorapi.DownloadRecord{ID: "d1", SessionID: "s1", TaskID: "t1", RemotePath: "/tmp/a.txt", Name: "a.txt", Status: "queued"}, nil
}
func (fakeService) Downloads() []operatorapi.DownloadRecord {
	return []operatorapi.DownloadRecord{{ID: "d1", SessionID: "s1", TaskID: "t1", RemotePath: "/tmp/a.txt", Name: "a.txt", Status: "saved"}}
}
func (fakeService) DownloadFile(string) ([]byte, error) { return []byte("test"), nil }
func (fakeService) DeleteDownload(string) error         { return nil }
func (fakeService) QueueUpload(string, string, string, []byte, string) (operatorapi.UploadRecord, error) {
	return operatorapi.UploadRecord{ID: "u1", SessionID: "s1", TaskID: "t1", LocalName: "a.txt", RemotePath: "/tmp/a.txt", Status: "queued"}, nil
}
func (fakeService) Uploads() []operatorapi.UploadRecord {
	return []operatorapi.UploadRecord{{ID: "u1", SessionID: "s1", TaskID: "t1", LocalName: "a.txt", RemotePath: "/tmp/a.txt", Status: "saved"}}
}
func (fakeService) DeleteUpload(string) error                { return nil }
func (fakeService) AuditEvents(int) []operatorapi.AuditEvent { return nil }
func (fakeService) ExportSession(string) (*operatorapi.SessionExport, error) {
	return &operatorapi.SessionExport{Session: operatorapi.Session{ID: "s1"}}, nil
}
func (fakeService) OperatorClients() []operatorapi.OperatorClient { return nil }
func (fakeService) Listeners() []operatorapi.Listener {
	return []operatorapi.Listener{{Name: "default", Type: "https-beacon", BindAddr: "127.0.0.1:8443", PublicURL: "https://127.0.0.1:8443", Status: "running"}}
}
func (fakeService) AddListener(string, string, string) error                 { return nil }
func (fakeService) AddListenerWithType(string, string, string, string) error { return nil }
func (fakeService) UpdateListener(string, string, string, string, string) error {
	return nil
}
func (fakeService) StopListener(string) error { return nil }
func (fakeService) AgentMTLSBundle() (*operatorapi.AgentMTLSBundle, error) {
	return &operatorapi.AgentMTLSBundle{ServerCertPEM: "server", CACertPEM: "ca", ClientCertPEM: "cert", ClientKeyPEM: "key"}, nil
}
func (fakeService) AddResultHandler(func(operatorapi.ResultEvent)) {}

func TestAPIRequiresBearerToken(t *testing.T) {
	api := New(fakeService{}, "secret")
	handler := api.routes()

	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}

func TestAPISessionsEndpoint(t *testing.T) {
	api := New(fakeService{}, "secret")
	handler := api.routes()

	req := httptest.NewRequest(http.MethodGet, "/api/sessions", nil)
	req.Header.Set("Authorization", "Bearer secret")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "application/json") {
		t.Fatalf("content-type = %q", ct)
	}
}

func TestAPITracksClients(t *testing.T) {
	api := New(fakeService{}, "secret")
	handler := api.routes()

	req := httptest.NewRequest(http.MethodGet, "/api/sessions", nil)
	req.RemoteAddr = "192.168.0.50:50000"
	req.Header.Set("Authorization", "Bearer secret")
	req.Header.Set("User-Agent", "rangoon-client-test")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	clients := api.OperatorClients()
	if len(clients) != 1 {
		t.Fatalf("clients = %#v", clients)
	}
	if clients[0].RemoteAddr != "192.168.0.50:50000" {
		t.Fatalf("remote addr = %q", clients[0].RemoteAddr)
	}
	if clients[0].Requests != 1 {
		t.Fatalf("requests = %d", clients[0].Requests)
	}
}

func TestAPITracksNamedClientsAsOneClient(t *testing.T) {
	api := New(fakeService{}, "secret")
	handler := api.routes()

	for _, remote := range []string{"192.168.0.50:50000", "192.168.0.50:50001"} {
		req := httptest.NewRequest(http.MethodGet, "/api/sessions", nil)
		req.RemoteAddr = remote
		req.Header.Set("Authorization", "Bearer secret")
		req.Header.Set("User-Agent", "rangoon-client-test")
		req.Header.Set("X-Rangoon-Client-Name", "client-a")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d", rec.Code)
		}
	}
	clients := api.OperatorClients()
	if len(clients) != 1 {
		t.Fatalf("clients = %#v", clients)
	}
	if clients[0].Name != "client-a" {
		t.Fatalf("name = %q", clients[0].Name)
	}
	if clients[0].Requests != 2 {
		t.Fatalf("requests = %d", clients[0].Requests)
	}
}

func TestAPIListenersEndpoint(t *testing.T) {
	api := New(fakeService{}, "secret")
	handler := api.routes()

	req := httptest.NewRequest(http.MethodGet, "/api/listeners", nil)
	req.Header.Set("Authorization", "Bearer secret")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "default") {
		t.Fatalf("listeners response = %s", rec.Body.String())
	}
}

func TestAPISessionRemove(t *testing.T) {
	api := New(fakeService{}, "secret")
	handler := api.routes()

	req := httptest.NewRequest(http.MethodDelete, "/api/sessions/s1", nil)
	req.Header.Set("Authorization", "Bearer secret")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestAPITaskCancel(t *testing.T) {
	api := New(fakeService{}, "secret")
	handler := api.routes()

	req := httptest.NewRequest(http.MethodDelete, "/api/sessions/s1/tasks/t1", nil)
	req.Header.Set("Authorization", "Bearer secret")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestAPIListenerCreate(t *testing.T) {
	api := New(fakeService{}, "secret")
	handler := api.routes()

	req := httptest.NewRequest(http.MethodPost, "/api/listeners", bytes.NewBufferString(`{"name":"lab","bind_addr":"127.0.0.1:18443","public_url":"https://127.0.0.1:18443"}`))
	req.Header.Set("Authorization", "Bearer secret")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestAPIOperatorTerminalLog(t *testing.T) {
	api := New(fakeService{}, "secret")
	handler := api.routes()

	req := httptest.NewRequest(http.MethodPost, "/api/operator/terminal", bytes.NewBufferString(`{"session_id":"s1","line":"help macos","source":"test"}`))
	req.Header.Set("Authorization", "Bearer secret")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Rangoon-Client-Name", "operator-a")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestAPILoginWithPassword(t *testing.T) {
	auth, err := SetPasswordAuth(t.TempDir(), "correct horse battery staple")
	if err != nil {
		t.Fatal(err)
	}
	api := New(fakeService{}, "issued-token", auth)
	handler := api.routes()

	req := httptest.NewRequest(http.MethodPost, "/api/login", bytes.NewBufferString(`{"password":"correct horse battery staple"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "issued-token") {
		t.Fatalf("login response did not include token: %s", rec.Body.String())
	}
}

func TestAPILoginRejectsBadPassword(t *testing.T) {
	auth, err := SetPasswordAuth(t.TempDir(), "correct horse battery staple")
	if err != nil {
		t.Fatal(err)
	}
	api := New(fakeService{}, "issued-token", auth)
	handler := api.routes()

	req := httptest.NewRequest(http.MethodPost, "/api/login", bytes.NewBufferString(`{"password":"wrong password"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}
