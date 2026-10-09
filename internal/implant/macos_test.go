//go:build darwin

package implant

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)




func TestBrowserHistorySynthetic(t *testing.T) {
	base := t.TempDir()
	profile := filepath.Join(base, "Default")
	if err := os.MkdirAll(profile, 0o755); err != nil {
		t.Fatal(err)
	}

	db := filepath.Join(profile, "History")


	out, err := exec.Command("/usr/bin/sqlite3", db,
		"CREATE TABLE urls (id INTEGER PRIMARY KEY, url LONGVARCHAR, title LONGVARCHAR, visit_count INTEGER, typed_count INTEGER, last_visit_time INTEGER NOT NULL DEFAULT 0, hidden INTEGER DEFAULT 0);",
		"INSERT INTO urls (url, title, last_visit_time) VALUES ('https://lab.test/checkin', 'Lab Checkin', 13300000000000000);",
	).CombinedOutput()
	if err != nil {
		t.Skipf("sqlite3 unavailable: %v: %s", err, out)
	}

	got, err := browserHistory(base)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "https://lab.test/checkin") {
		t.Fatalf("synthetic history row missing from output:\n%s", got)
	}
	if !strings.Contains(got, "Lab Checkin") {
		t.Fatalf("title missing from output:\n%s", got)
	}
}

func TestExpandHostsPrefix(t *testing.T) {
	ips, err := expandHosts("192.168.77")
	if err != nil {
		t.Fatal(err)
	}
	if len(ips) != 254 {
		t.Fatalf("prefix expansion: got %d hosts, want 254", len(ips))
	}
	if ips[0] != "192.168.77.1" || ips[253] != "192.168.77.254" {
		t.Fatalf("prefix bounds wrong: %s .. %s", ips[0], ips[253])
	}
}

func TestExpandHostsCIDR(t *testing.T) {
	ips, err := expandHosts("10.1.1.0/29")
	if err != nil {
		t.Fatal(err)
	}

	if len(ips) != 6 {
		t.Fatalf("cidr expansion: got %d hosts, want 6: %v", len(ips), ips)
	}
	if ips[0] != "10.1.1.1" || ips[5] != "10.1.1.6" {
		t.Fatalf("cidr bounds wrong: %v", ips)
	}
}

func TestExpandHostsRejectsGarbage(t *testing.T) {
	if _, err := expandHosts("not-an-ip"); err == nil {
		t.Fatal("garbage base accepted")
	}
	if _, err := expandHosts("10.0.0.0/99"); err == nil {
		t.Fatal("bad mask accepted")
	}
}
