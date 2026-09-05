package httpsbeacon

import (
	"testing"
	"time"

	"rangoon/internal/protocol"
)

func TestIsIdleReply(t *testing.T) {
	cases := []struct {
		name string
		env  *protocol.Envelope
		want bool
	}{
		{"small ok ciphertext", &protocol.Envelope{Type: "msg", Ct: make([]byte, 29)}, true},
		{"tasked ciphertext", &protocol.Envelope{Type: "msg", Ct: make([]byte, 500)}, false},
		{"init ack", &protocol.Envelope{Type: "init_ack"}, false},
		{"error", &protocol.Envelope{Type: "error", Err: "x"}, false},
	}
	for _, tc := range cases {
		if got := isIdleReply(tc.env); got != tc.want {
			t.Errorf("%s: isIdleReply=%v want %v", tc.name, got, tc.want)
		}
	}
}

func TestPendingStorePutTake(t *testing.T) {
	p := newPendingStore()
	env := &protocol.Envelope{Type: "msg", Ct: make([]byte, 500)}

	token := p.put(env, true)
	if token == "" {
		t.Fatal("empty token")
	}

	item, ok := p.take(token)
	if !ok || item.env != env || !item.wasCover {
		t.Fatalf("take: ok=%v env mismatch", ok)
	}

	// one-time fetch: second take must miss
	if _, ok := p.take(token); ok {
		t.Fatal("token reusable after fetch")
	}

	// empty token never matches
	if _, ok := p.take(""); ok {
		t.Fatal("empty token matched")
	}
}

func TestPendingStoreExpiry(t *testing.T) {
	p := newPendingStore()
	env := &protocol.Envelope{Type: "msg", Ct: make([]byte, 500)}
	token := p.put(env, true)

	p.mu.Lock()
	item := p.items[token]
	item.expires = time.Now().Add(-time.Second)
	p.items[token] = item
	p.mu.Unlock()

	// an expired entry is pruned by the next put and never served
	p.put(&protocol.Envelope{Type: "msg", Ct: make([]byte, 10)}, false)
	if _, ok := p.take(token); ok {
		t.Fatal("expired token served")
	}
}
