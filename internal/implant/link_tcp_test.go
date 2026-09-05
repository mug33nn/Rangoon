package implant

import (
	"net"
	"strings"
	"testing"
)

func TestLinkTCPCommandStartStop(t *testing.T) {
	a := &agent{linkTCP: make(map[string]net.Listener)}

	out, err := a.linkTCPCommand([]string{"127.0.0.1", "0"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "link_tcp listening on") {
		t.Fatalf("start output = %q", out)
	}

	out, err = a.linkTCPCommand([]string{"stop", "0"})
	if err != nil {
		t.Fatal(err)
	}
	if out != "link_tcp stopped on port 0" {
		t.Fatalf("stop output = %q", out)
	}
}
