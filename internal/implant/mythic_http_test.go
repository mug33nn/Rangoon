package implant

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"

	"rangoon/internal/config"
	"rangoon/internal/mythiccrypto"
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

func TestSplitMetaAddrsStripsCIDR(t *testing.T) {
	got := splitMetaAddrs("127.0.0.1/8, 192.168.0.206/24, fe80::1/64")
	want := []string{"192.168.0.206", "fe80::1", "127.0.0.1"}
	if len(got) != len(want) {
		t.Fatalf("len = %d, want %d: %#v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("addr[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestMythicAESPackRoundTrip(t *testing.T) {
	uuid := "12345678-1234-1234-1234-123456789abc"
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		t.Fatal(err)
	}
	in := mythicGetTaskingRequest{Action: "get_tasking", TaskingSize: -1}

	body, err := mythicPack(uuid, in, key)
	if err != nil {
		t.Fatalf("pack: %v", err)
	}
	s := string(body)
	if _, err := base64.StdEncoding.DecodeString(s); err != nil {
		t.Fatalf("encrypted body must be a single base64 blob: %v", err)
	}
	if strings.Contains(s, "get_tasking") {
		t.Fatal("action leaked into the plaintext layer")
	}

	var out mythicGetTaskingResponse
	gotUUID, err := mythicUnpack(body, &out, key)
	if err != nil {
		t.Fatalf("unpack: %v", err)
	}
	if gotUUID != uuid {
		t.Fatalf("request round trip should return the UUID prefix, got %q", gotUUID)
	}
	if out.Action != "get_tasking" {
		t.Fatalf("action = %q", out.Action)
	}

	// response side: Mythic may reply with a bare blob, no UUID prefix
	respJSON, err := json.Marshal(mythicGetTaskingResponse{Action: "get_tasking", Tasks: nil})
	if err != nil {
		t.Fatal(err)
	}
	respBlob, err := mythiccrypto.Encrypt(key, respJSON)
	if err != nil {
		t.Fatal(err)
	}
	var respOut mythicGetTaskingResponse
	prefix, err := mythicUnpack([]byte(respBlob), &respOut, key)
	if err != nil {
		t.Fatalf("unpack response: %v", err)
	}
	if prefix != "" || respOut.Action != "get_tasking" {
		t.Fatalf("prefix-less response mismatch: prefix=%q action=%q", prefix, respOut.Action)
	}
}

func TestMythicPackRejectsWrongKey(t *testing.T) {
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		t.Fatal(err)
	}
	body, err := mythicPack("12345678-1234-1234-1234-123456789abc",
		mythicCheckinRequest{Action: "checkin"}, key)
	if err != nil {
		t.Fatal(err)
	}
	wrong := make([]byte, 32)
	if _, err := rand.Read(wrong); err != nil {
		t.Fatal(err)
	}
	var out mythicCheckinResponse
	if _, err := mythicUnpack(body, &out, wrong); err != mythiccrypto.ErrBadHMAC {
		t.Fatalf("want ErrBadHMAC, got %v", err)
	}
}

func TestMythicConfiguredKeyModes(t *testing.T) {
	origType, origKey := config.MythicCryptoType, config.MythicEncKey
	defer func() {
		config.MythicCryptoType, config.MythicEncKey = origType, origKey
	}()

	if k, err := mythicConfiguredKey(); err != nil || k != nil {
		t.Fatalf("default should be plaintext, got key=%v err=%v", k, err)
	}
	setConfig := func(ct, key string) {
		config.MythicCryptoType, config.MythicEncKey = ct, key
	}
	setConfig("aes256_hmac", base64.StdEncoding.EncodeToString(make([]byte, 32)))
	if k, err := mythicConfiguredKey(); err != nil || len(k) != 32 {
		t.Fatalf("aes256_hmac key parse failed: %v", err)
	}
	setConfig("rot13", "")
	if _, err := mythicConfiguredKey(); err == nil {
		t.Fatal("unknown crypto type accepted")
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
		{name: "whoami", command: "whoami", params: nil, want: nil},
		{name: "env", command: "env", params: nil, want: nil},
		{name: "rm", command: "rm", params: map[string]any{"path": "/tmp/x"}, want: []string{"/tmp/x"}},
		{name: "shell", command: "shell", params: map[string]any{"command_line": "id; uname"}, want: []string{"id; uname"}},
		{name: "exec", command: "exec", params: map[string]any{"program": "/bin/sleep", "arguments": "5"}, want: []string{"/bin/sleep", "5"}},
		{name: "find", command: "find", params: map[string]any{"path": "/tmp", "pattern": "*.conf"}, want: []string{"/tmp", "*.conf"}},
		{name: "portscan", command: "portscan", params: map[string]any{"host": "10.0.0.1", "ports": "22, 80 443"}, want: []string{"10.0.0.1", "22", "80", "443"}},
		{name: "rportfwd", command: "rportfwd", params: map[string]any{"port": 8080.0, "host": "1.2.3.4", "dport": 445.0}, want: []string{"8080", "1.2.3.4", "445"}},
		{name: "link_tcp", command: "link_tcp", params: map[string]any{"port": 9000.0}, want: []string{"9000"}},
		{name: "rspawnto", command: "rspawnto", params: map[string]any{"program": "/bin/sleep", "arguments": "60"}, want: []string{"/bin/sleep", "60"}},
		{name: "rinject", command: "rinject", params: map[string]any{"pid": 1234.0, "hexshell": "c0035fd6"}, want: []string{"1234", "hex:c0035fd6"}},
		{name: "sshexec", command: "sshexec", params: map[string]any{"host": "1.2.3.4", "username": "u", "key_path": "/tmp/k", "command": "id"}, want: []string{"1.2.3.4", "u", "/tmp/k", "id"}},
		{name: "cat", command: "cat", params: map[string]any{"path": "/etc/hostname"}, want: []string{"cat", "/etc/hostname"}},
		{name: "keychain_find", command: "keychain_find", params: map[string]any{"name": "github"}, want: []string{"github"}},
		{name: "jxa", command: "jxa", params: map[string]any{"script": "app.displayDialog('x')"}, want: []string{"app.displayDialog('x')"}},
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

func TestMythicCommandAlias(t *testing.T) {
	task, err := rangoonTaskFromMythic(mythicTask{
		ID:         "t1",
		Command:    "cat",
		Parameters: `{"path":"/etc/hostname"}`,
	})
	if err != nil {
		t.Fatal(err)
	}
	if task.Cmd != "shell" || len(task.Args) != 2 || task.Args[0] != "cat" || task.Args[1] != "/etc/hostname" {
		t.Fatalf("cat alias mismatch: %+v", task)
	}

	task, err = rangoonTaskFromMythic(mythicTask{
		ID:      "t2",
		Command: "env",
	})
	if err != nil {
		t.Fatal(err)
	}
	if task.Cmd != "env" || task.Args != nil {
		t.Fatalf("env passthrough mismatch: %+v", task)
	}
}

func TestMythicFileParam(t *testing.T) {
	cases := []struct {
		name   string
		params map[string]any
		want   string
	}{
		{"plain uuid", map[string]any{"file": "abc-123"}, "abc-123"},
		{"wrapped file_id", map[string]any{"file": map[string]any{"file_id": "f1"}}, "f1"},
		{"wrapped agent_file_id", map[string]any{"file": map[string]any{"agent_file_id": "f2"}}, "f2"},
		{"missing", map[string]any{"path": "/tmp"}, ""},
		{"nil", map[string]any{"file": nil}, ""},
	}
	for _, tc := range cases {
		if got := mythicFileParam(tc.params); got != tc.want {
			t.Fatalf("%s: got %q want %q", tc.name, got, tc.want)
		}
	}
}
