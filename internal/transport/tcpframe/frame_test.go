package tcpframe

import (
	"bytes"
	"io"
	"testing"
)

func TestFrameRoundTrip(t *testing.T) {
	var buf bytes.Buffer
	want := []byte(`{"type":"msg"}`)
	if err := Write(&buf, want); err != nil {
		t.Fatal(err)
	}
	got, err := Read(&buf)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("frame = %q, want %q", got, want)
	}
}

func TestFrameRejectsEmpty(t *testing.T) {
	if err := Write(io.Discard, nil); err == nil {
		t.Fatal("expected empty frame error")
	}
}

func TestFrameRejectsOversizeRead(t *testing.T) {
	buf := bytes.NewBuffer([]byte{0xff, 0xff, 0xff, 0xff})
	if _, err := Read(buf); err == nil {
		t.Fatal("expected oversized frame error")
	}
}
