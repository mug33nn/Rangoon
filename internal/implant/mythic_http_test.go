package implant

import (
	"encoding/json"
	"testing"
)

func TestMythicPlaintextPackRoundTrip(t *testing.T) {
	uuid := "12345678-1234-1234-1234-123456789abc"
	in := mythicGetTaskingRequest{Action: "get_tasking", TaskingSize: -1}

	body, err := mythicPackPlaintext(uuid, in)
	if err != nil {
		t.Fatalf("pack: %v", err)
	}

	var out mythicGetTaskingRequest
	gotUUID, err := mythicUnpackPlaintext(body, &out)
	if err != nil {
		t.Fatalf("unpack: %v", err)
	}
	if gotUUID != uuid {
		t.Fatalf("uuid = %q, want %q", gotUUID, uuid)
	}
	if out.Action != in.Action || out.TaskingSize != in.TaskingSize {
		t.Fatalf("message = %+v, want %+v", out, in)
	}
}

func TestRangoonArgsFromMythic(t *testing.T) {
	tests := []struct {
		name    string
		command string
		params  map[string]any
		want    []string
	}{
		{name: "ls default", command: "ls", params: nil, want: []string{"."}},
		{name: "ls path", command: "ls", params: map[string]any{"path": "/tmp"}, want: []string{"/tmp"}},
		{name: "cd path", command: "cd", params: map[string]any{"path": "/opt"}, want: []string{"/opt"}},
		{name: "sleep", command: "sleep", params: map[string]any{"seconds": 30.0, "jitter": 15.0}, want: []string{"30", "15"}},
		{name: "pwd", command: "pwd", params: nil, want: nil},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			raw := ""
			if tc.params != nil {
				b, err := json.Marshal(tc.params)
				if err != nil {
					t.Fatal(err)
				}
				raw = string(b)
			}
			got, err := rangoonArgsFromMythic(tc.command, raw)
			if err != nil {
				t.Fatalf("rangoonArgsFromMythic: %v", err)
			}
			if len(got) != len(tc.want) {
				t.Fatalf("args = %#v, want %#v", got, tc.want)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Fatalf("args = %#v, want %#v", got, tc.want)
				}
			}
		})
	}
}
