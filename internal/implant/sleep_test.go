package implant

import "testing"

func TestParseJitterValueAcceptsPercentAndFraction(t *testing.T) {
	cases := []struct {
		raw  string
		want float64
	}{
		{"0", 0},
		{"1", 0.01},
		{"10", 0.10},
		{"50", 0.50},
		{"100", 1.0},
		{"10%", 0.10},
		{"0.5", 0.50},
		{"0.2", 0.20},
		{"1.0", 1.0},
	}
	for _, tc := range cases {
		got, err := parseJitterValue(tc.raw)
		if err != nil {
			t.Fatalf("%q: unexpected error: %v", tc.raw, err)
		}
		if got != tc.want {
			t.Fatalf("%q: got %v, want %v", tc.raw, got, tc.want)
		}
	}
}

func TestParseJitterValueRejectsBadValues(t *testing.T) {
	for _, raw := range []string{"-1", "101", "1.1", "bad"} {
		if got, err := parseJitterValue(raw); err == nil {
			t.Fatalf("%q: got %v, want error", raw, got)
		}
	}
}
