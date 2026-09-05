package implant

import (
	"os"
	"strings"
	"testing"

	"rangoon/internal/protocol"
)

// Safe paths only: rspawnto set/show and error handling. Nothing spawns
// or injects (rspawn itself is exercised only in the course lab).
func TestRSpawnToSetShow(t *testing.T) {
	const candidate = "/bin/sleep"
	if _, err := os.Stat(candidate); err != nil {
		t.Skipf("%s is not available: %v", candidate, err)
	}
	a := &agent{}

	res := Execute(protocol.Task{ID: "t1", Cmd: "rspawnto"}, a)
	if res.Error != "" {
		t.Fatalf("show unset failed: %s", res.Error)
	}
	if res.Data != "rspawnto: not set" {
		t.Fatalf("show unset mismatch: %q", res.Data)
	}

	res = Execute(protocol.Task{ID: "t2", Cmd: "rspawnto", Args: []string{candidate, "30"}}, a)
	if res.Error != "" {
		t.Fatalf("set failed: %s", res.Error)
	}
	if res.Data != "" {
		t.Fatalf("set should be quiet on success, got: %q", res.Data)
	}

	res = Execute(protocol.Task{ID: "t3", Cmd: "rspawnto"}, a)
	if res.Error != "" {
		t.Fatalf("show set failed: %s", res.Error)
	}
	if res.Data != "rspawnto: "+candidate+" 30" {
		t.Fatalf("show set mismatch: %q", res.Data)
	}
}

func TestRSpawnToRejectsMissingPath(t *testing.T) {
	a := &agent{}

	res := Execute(protocol.Task{ID: "t1", Cmd: "rspawnto", Args: []string{"/nonexistent/rangoon-sleep"}}, a)
	if res.Error == "" {
		t.Fatalf("expected error for missing path, got: %q", res.Data)
	}
	if !strings.Contains(res.Error, "rspawnto: /nonexistent/rangoon-sleep") {
		t.Fatalf("error %q does not name the path", res.Error)
	}

	// a failed set must not change the stored value
	res = Execute(protocol.Task{ID: "t2", Cmd: "rspawnto"}, a)
	if res.Data != "rspawnto: not set" {
		t.Fatalf("failed set changed state: %q", res.Data)
	}
}

func TestRSpawnRequiresTarget(t *testing.T) {
	a := &agent{}

	res := Execute(protocol.Task{ID: "t1", Cmd: "rspawn"}, a)
	if res.Error == "" {
		t.Fatalf("expected error with no target set, got: %q", res.Data)
	}
	if !strings.Contains(res.Error, "no spawn target") {
		t.Fatalf("error %q does not mention missing target", res.Error)
	}
}
