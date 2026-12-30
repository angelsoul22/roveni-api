package handlers

import "testing"

func TestNormalizeRPCode(t *testing.T) {
	cases := map[string]string{
		"  carlos10 ":  "CARLOS10",
		"rp-sofia_26!": "RP-SOFIA_26",
		"   ":          "",
		"juan perez":   "JUANPEREZ",
	}
	for in, want := range cases {
		if got := NormalizeRPCode(in); got != want {
			t.Fatalf("NormalizeRPCode(%q) = %q; want %q", in, got, want)
		}
	}
}
