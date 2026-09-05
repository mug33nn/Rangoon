package implant

import (
	"os"
	"strconv"
	"strings"
	"testing"

	"rangoon/internal/protocol"
)

// Error-path coverage only: none of these cases reach the injector,
// so no process on the test machine is touched.
func TestRInjectUsageValidation(t *testing.T) {
	a := &agent{}

	cases := []struct {
		name string
		args []string
		want string
	}{
		{"no args", nil, "usage: rinject"},
		{"one arg", []string{"123"}, "usage: rinject"},
		{"three args", []string{"123", "/tmp/x", "y"}, "usage: rinject"},
		{"non-numeric pid", []string{"abc", "/tmp/x"}, `invalid pid "abc"`},
		{"negative pid", []string{"-5", "/tmp/x"}, `invalid pid "-5"`},
		{"zero pid", []string{"0", "/tmp/x"}, `invalid pid "0"`},
		{"self pid", []string{strconv.Itoa(os.Getpid()), "/tmp/x"}, "refusing to inject into the agent process itself"},
		{"missing file", []string{"99999", "/nonexistent/rangoon-test-sc.bin"}, "read shellcode"},
		{"bad hex", []string{"99999", "hex:zz"}, "hex literal"},
		{"empty hex", []string{"99999", "hex:"}, "shellcode is empty"},
	}
	for _, tc := range cases {
		res := Execute(protocol.Task{ID: tc.name, Cmd: "rinject", Args: tc.args}, a)
		if res.Error == "" {
			t.Fatalf("%s: expected error, got result:\n%s", tc.name, res.Data)
		}
		if !strings.Contains(res.Error, tc.want) {
			t.Fatalf("%s: error %q does not contain %q", tc.name, res.Error, tc.want)
		}
	}
}
