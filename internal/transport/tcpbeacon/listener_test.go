package tcpbeacon

import (
	"context"
	"net"
	"testing"
	"time"

	"rangoon/internal/protocol"
	"rangoon/internal/transport"
	"rangoon/internal/transport/tcpframe"
)

func TestListenerFrameExchange(t *testing.T) {
	probe, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := probe.Addr().String()
	if err := probe.Close(); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	listener := New(transport.Config{
		Type:     transport.TypeTCPBeacon,
		BindAddr: addr,
		Envelope: func(env *protocol.Envelope) *protocol.Envelope {
			return &protocol.Envelope{Type: "msg", SessionID: env.SessionID}
		},
	})
	ready := make(chan error, 1)
	go listener.Start(ctx, ready)
	select {
	case err := <-ready:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("listener did not become ready")
	}

	conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	body, err := protocol.WrapEnvelope(&protocol.Envelope{Type: "msg", SessionID: "s1"})
	if err != nil {
		t.Fatal(err)
	}
	if err := tcpframe.Write(conn, body); err != nil {
		t.Fatal(err)
	}
	respBody, err := tcpframe.Read(conn)
	if err != nil {
		t.Fatal(err)
	}
	resp, _, err := protocol.UnwrapEnvelope(respBody)
	if err != nil {
		t.Fatal(err)
	}
	if resp.Type != "msg" || resp.SessionID != "s1" {
		t.Fatalf("response = %#v", resp)
	}
}
