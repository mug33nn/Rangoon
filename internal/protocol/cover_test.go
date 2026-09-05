package protocol

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"testing"
)

func TestCoverRoundTrip(t *testing.T) {
	env := &Envelope{
		SessionID: "deadbeef",
		Type:      "msg",
		Nonce:     []byte("123456789012"),
		Ct:        []byte("ciphertext-bytes"),
	}

	wrapped, err := WrapEnvelope(env)
	if err != nil {
		t.Fatal(err)
	}
	if len(wrapped) < 512 {
		t.Fatalf("wrapped payload below minimum bucket: %d", len(wrapped))
	}

	got, wasCover, err := UnwrapEnvelope(wrapped)
	if err != nil || !wasCover {
		t.Fatalf("unwrap: cover=%v err=%v", wasCover, err)
	}
	if got.SessionID != env.SessionID || got.Type != env.Type ||
		!bytes.Equal(got.Nonce, env.Nonce) || !bytes.Equal(got.Ct, env.Ct) {
		t.Fatalf("round trip mismatch: %+v", got)
	}
}

func TestCoverHidesRawShape(t *testing.T) {
	wrapped, err := WrapEnvelope(&Envelope{Type: "init", Pub: []byte("x")})
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(wrapped, []byte(`"nonce"`)) {
		t.Fatal("raw envelope field names leak through the cover")
	}
	var cover map[string]any
	if err := json.Unmarshal(wrapped, &cover); err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"etag", "last_modified", "cache_status", "ttl"} {
		if _, ok := cover[field]; !ok {
			t.Fatalf("cover missing plausible field %q", field)
		}
	}
}

func TestUnwrapLegacyRaw(t *testing.T) {
	raw, _ := json.Marshal(&Envelope{Type: "msg", SessionID: "x"})
	env, wasCover, err := UnwrapEnvelope(raw)
	if err != nil || wasCover {
		t.Fatalf("legacy decode: cover=%v err=%v", wasCover, err)
	}
	if env.Type != "msg" {
		t.Fatalf("legacy payload mismatch: %+v", env)
	}
}

func TestCoverBucketRandomization(t *testing.T) {
	// same payload, repeated: at least two distinct sizes should occur
	sizes := map[int]bool{}
	for i := 0; i < 24; i++ {
		w, err := WrapEnvelope(&Envelope{Type: "ping"})
		if err != nil {
			t.Fatal(err)
		}
		sizes[len(w)] = true
	}
	if len(sizes) < 2 {
		t.Fatalf("padding not randomized: sizes=%v", sizes)
	}
}

func TestCoverEnvelopeBase64WellFormed(t *testing.T) {
	w, err := WrapEnvelope(&Envelope{Type: "init", Pub: []byte("pubkey")})
	if err != nil {
		t.Fatal(err)
	}
	var cover struct {
		ETag string `json:"etag"`
	}
	if err := json.Unmarshal(w, &cover); err != nil {
		t.Fatal(err)
	}
	if _, err := base64.StdEncoding.DecodeString(cover.ETag); err != nil {
		t.Fatalf("etag not base64: %v", err)
	}
}
