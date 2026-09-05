package operatorlocal

import (
	"context"
	"testing"
	"time"

	"rangoon/internal/operatorapi"
	"rangoon/internal/operatorstore"
	"rangoon/internal/server"
)

func TestStopAllListenersStopsOwnedListeners(t *testing.T) {
	dir := t.TempDir()
	store, err := operatorstore.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	svc := NewWithOptions(server.New("test-psk"), store, Options{
		Context:  ctx,
		StateDir: dir,
		TLSHosts: []string{"127.0.0.1"},
	})

	if err := svc.AddListener("lab", "127.0.0.1:0", "https://127.0.0.1:8443"); err != nil {
		t.Fatal(err)
	}
	if got := svc.Listeners(); len(got) != 1 || got[0].Status != "running" {
		t.Fatalf("listener not running: %#v", got)
	}

	if err := svc.StopAllListeners(time.Second); err != nil {
		t.Fatal(err)
	}
	if got := svc.Listeners(); len(got) != 1 || got[0].Status != "stopped" {
		t.Fatalf("listener not stopped: %#v", got)
	}
	if err := svc.StopAllListeners(time.Second); err != nil {
		t.Fatalf("second stop should be idempotent: %v", err)
	}
}

func TestStopListenerRemovesRunningListenerAndStoredDefinition(t *testing.T) {
	dir := t.TempDir()
	store, err := operatorstore.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	svc := NewWithOptions(server.New("test-psk"), store, Options{
		Context:  ctx,
		StateDir: dir,
		TLSHosts: []string{"127.0.0.1"},
	})

	if err := svc.AddListener("lab", "127.0.0.1:0", "https://127.0.0.1:8443"); err != nil {
		t.Fatal(err)
	}
	if err := svc.StopListener("lab"); err != nil {
		t.Fatal(err)
	}
	if got := svc.Listeners(); len(got) != 0 {
		t.Fatalf("listener still visible after stop: %#v", got)
	}
	if got := store.Listeners(); len(got) != 0 {
		t.Fatalf("stored listener still exists after stop: %#v", got)
	}
	if err := svc.StopListener("lab"); err != nil {
		t.Fatalf("second stop should be idempotent: %v", err)
	}
}

func TestUpdateListenerRestartsSamePortListener(t *testing.T) {
	dir := t.TempDir()
	store, err := operatorstore.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	svc := NewWithOptions(server.New("test-psk"), store, Options{
		Context:  ctx,
		StateDir: dir,
		TLSHosts: []string{"127.0.0.1"},
	})

	if err := svc.AddListener("lab", "127.0.0.1:0", "https://127.0.0.1:8443"); err != nil {
		t.Fatal(err)
	}
	before := svc.Listeners()
	if len(before) != 1 {
		t.Fatalf("listeners before update = %#v", before)
	}
	if err := svc.UpdateListener("lab", "https-beacon", "lab2", before[0].BindAddr, "https://127.0.0.1:9443"); err != nil {
		t.Fatal(err)
	}
	after := svc.Listeners()
	if len(after) != 1 || after[0].Name != "lab2" || after[0].Status != "running" {
		t.Fatalf("listeners after update = %#v", after)
	}
}

func TestNormalizeBindAddrWildcard(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"0.0.0.0:8443", ":8443"},
		{"[::]:9443", ":9443"},
		{":10443", ":10443"},
		{"127.0.0.1:8443", "127.0.0.1:8443"},
	}

	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			got, err := normalizeBindAddr(tt.in)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Fatalf("normalizeBindAddr(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestNormalizeBindAddrRejectsBadInput(t *testing.T) {
	for _, in := range []string{"", "0.0.0.0", "https://127.0.0.1:8443"} {
		t.Run(in, func(t *testing.T) {
			if _, err := normalizeBindAddr(in); err == nil {
				t.Fatalf("normalizeBindAddr(%q) accepted bad input", in)
			}
		})
	}
}

func TestDefaultPublicURLForTransportUsesReachableHost(t *testing.T) {
	cases := []struct {
		name      string
		transport string
		bindAddr  string
		want      string
	}{
		{"https any", "https-beacon", ":8443", "https://127.0.0.1:8443"},
		{"ws any", "websocket-tls", ":8445", "wss://127.0.0.1:8445"},
		{"quic any", "quic", ":8446", "quic://127.0.0.1:8446"},
		{"tcp any", "tcp-beacon", ":8447", "tcp://127.0.0.1:8447"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := defaultPublicURLForTransport(tc.transport, tc.bindAddr); got != tc.want {
				t.Fatalf("defaultPublicURLForTransport = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestStopAllListenerTransportTypes(t *testing.T) {
	cases := []struct {
		name      string
		transport string
		bindAddr  string
		publicURL string
	}{
		{"https", "https-beacon", "127.0.0.1:0", "https://127.0.0.1:8443"},
		{"mtls", "https-mtls-beacon", "127.0.0.1:0", "https://127.0.0.1:8444"},
		{"ws", "websocket-tls", "127.0.0.1:0", "wss://127.0.0.1:8445"},
		{"quic", "quic", "127.0.0.1:0", "quic://127.0.0.1:8446"},
		{"tcp", "tcp-beacon", "127.0.0.1:0", "tcp://127.0.0.1:8447"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			store, err := operatorstore.Open(dir)
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			svc := NewWithOptions(server.New("test-psk"), store, Options{
				Context:  ctx,
				StateDir: dir,
				TLSHosts: []string{"127.0.0.1"},
			})
			if err := svc.AddListenerWithType(tc.transport, tc.name, tc.bindAddr, tc.publicURL); err != nil {
				t.Fatal(err)
			}
			got := svc.Listeners()
			if len(got) != 1 {
				t.Fatalf("listeners = %#v", got)
			}
			if got[0].Type != tc.transport || got[0].Status != "running" {
				t.Fatalf("listener = %#v", got[0])
			}
			if err := svc.StopAllListeners(time.Second); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestRestoreListenersStartsSavedDefinitions(t *testing.T) {
	dir := t.TempDir()
	store, err := operatorstore.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SaveListener(operatorapi.Listener{
		Name:      "lab",
		Type:      "https-beacon",
		BindAddr:  "127.0.0.1:0",
		PublicURL: "https://127.0.0.1:8443",
	}); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	svc := NewWithOptions(server.New("test-psk"), store, Options{
		Context:  ctx,
		StateDir: dir,
		TLSHosts: []string{"127.0.0.1"},
	})
	if errs := svc.RestoreListeners(); len(errs) != 0 {
		t.Fatalf("restore errors = %#v", errs)
	}
	got := svc.Listeners()
	if len(got) != 1 || got[0].Name != "lab" || got[0].Status != "running" {
		t.Fatalf("listeners = %#v", got)
	}
	if err := svc.StopAllListeners(time.Second); err != nil {
		t.Fatal(err)
	}
}

func TestRemoveSessionDeletesOnlyExactStoredSession(t *testing.T) {
	dir := t.TempDir()
	store, err := operatorstore.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	first := operatorapi.Session{ID: "abc123", LastSeen: time.Now()}
	second := operatorapi.Session{ID: "abc456", LastSeen: time.Now()}
	if err := store.UpsertSession(first); err != nil {
		t.Fatal(err)
	}
	if err := store.UpsertSession(second); err != nil {
		t.Fatal(err)
	}

	svc := NewWithOptions(server.New("test-psk"), store, Options{StateDir: dir})
	if err := svc.RemoveSession(first.ID); err != nil {
		t.Fatal(err)
	}
	if _, ok := store.Session(first.ID); ok {
		t.Fatal("removed session still exists")
	}
	if _, ok := store.Session(second.ID); !ok {
		t.Fatal("unrelated session was removed")
	}
}

func TestRemoveSessionRejectsAmbiguousPrefix(t *testing.T) {
	dir := t.TempDir()
	store, err := operatorstore.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"abc123", "abc456"} {
		if err := store.UpsertSession(operatorapi.Session{ID: id, LastSeen: time.Now()}); err != nil {
			t.Fatal(err)
		}
	}

	svc := NewWithOptions(server.New("test-psk"), store, Options{StateDir: dir})
	if err := svc.RemoveSession("abc"); err == nil {
		t.Fatal("expected ambiguous prefix error")
	}
}

func TestSessionLivenessUsesLastSeen(t *testing.T) {
	recent := &server.Session{ID: "recent", LastSeen: time.Now().Add(-30 * time.Second)}
	stale := &server.Session{ID: "stale", LastSeen: time.Now().Add(-6 * time.Minute)}

	if got := fromServerSession(recent); !got.Live {
		t.Fatal("recent session should be live")
	}
	if got := fromServerSession(stale); got.Live {
		t.Fatal("stale session should not be live")
	}
}
