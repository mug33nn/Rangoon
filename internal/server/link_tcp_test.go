package server

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"

	"rangoon/internal/protocol"
)

func TestHandleLinkedEnvelopeCreatesChildSession(t *testing.T) {
	srv := New("test-psk")
	parent := &Session{
		ID:        "parent123456789",
		Key:       bytes.Repeat([]byte{1}, 32),
		LastSeen:  time.Now().Add(-time.Minute),
		PendingOp: make(map[string]string),
		upPending: make(map[string][]protocol.StreamMsg),
	}
	srv.sessions[parent.ID] = parent

	childPriv, err := protocol.GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}
	reply := sendParentLinkMessage(t, srv, parent, protocol.Inner{
		Type: "link_tcp",
		Links: []protocol.LinkEnvelope{
			{
				ID:       "l1",
				Envelope: &protocol.Envelope{Type: "init", Pub: childPriv.PublicKey().Bytes()},
			},
		},
	})
	if reply.Type != "link_tcp" {
		t.Fatalf("reply type = %q", reply.Type)
	}
	if len(reply.Links) != 1 {
		t.Fatalf("links = %#v", reply.Links)
	}
	childResp := reply.Links[0].Envelope
	if childResp == nil || childResp.Type != "init_ack" || childResp.SessionID == "" {
		t.Fatalf("child response = %#v", childResp)
	}
	child := srv.Get(childResp.SessionID)
	if child == nil {
		t.Fatal("child session not registered")
	}
	if child.ListenerType != "link_tcp" || child.ListenerName != "link_tcp:parent12" {
		t.Fatalf("child listener = %q/%q", child.ListenerType, child.ListenerName)
	}
}

func TestHandleLinkedEnvelopeDoesNotDrainParentTasks(t *testing.T) {
	srv := New("test-psk")
	parent := &Session{
		ID:        "parent123456789",
		Key:       bytes.Repeat([]byte{2}, 32),
		Tasks:     []protocol.Task{{ID: "t1", Cmd: "pwd"}},
		TaskLog:   []*TaskInfo{{ID: "t1", Cmd: "pwd", State: "queued"}},
		LastSeen:  time.Now().Add(-time.Minute),
		PendingOp: make(map[string]string),
		upPending: make(map[string][]protocol.StreamMsg),
	}
	srv.sessions[parent.ID] = parent

	reply := sendParentLinkMessage(t, srv, parent, protocol.Inner{
		Type:  "link_tcp",
		Links: []protocol.LinkEnvelope{{ID: "l1"}},
	})
	if len(reply.Links) != 1 || reply.Links[0].Err == "" {
		t.Fatalf("expected linked envelope error, got %#v", reply.Links)
	}
	if len(parent.Tasks) != 1 || parent.Tasks[0].ID != "t1" {
		t.Fatalf("parent tasks were drained: %#v", parent.Tasks)
	}
	if parent.TaskLog[0].State != "queued" {
		t.Fatalf("parent task state = %q", parent.TaskLog[0].State)
	}
}

func sendParentLinkMessage(t *testing.T, srv *Server, parent *Session, inner protocol.Inner) protocol.Inner {
	t.Helper()
	nonce, ct, err := protocol.Seal(parent.Key, marshal(&inner))
	if err != nil {
		t.Fatal(err)
	}
	resp, err := srv.HandleMsg(&protocol.Envelope{
		SessionID: parent.ID,
		Type:      "msg",
		Nonce:     nonce,
		Ct:        ct,
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp == nil || resp.Type != "msg" {
		t.Fatalf("parent response = %#v", resp)
	}
	pt, err := protocol.Open(parent.Key, resp.Nonce, resp.Ct)
	if err != nil {
		t.Fatal(err)
	}
	var out protocol.Inner
	if err := json.Unmarshal(pt, &out); err != nil {
		t.Fatal(err)
	}
	return out
}
