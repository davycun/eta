package plugin_auth

import "testing"

func TestTemplateTableNameComparison(t *testing.T) {
	for _, tc := range []struct {
		a, b  string
		match bool
	}{
		{"d_device", "d_device", true},
		{"device", "d_device", true},
		{"_device", "d__device", true},
		{"device", "evice", false},
		{"d_device", "d_evice", false},
		{"d_d_device", "d_device", false},
		{"d__device", "d_device", false},
		{"d_dd", "d_d", false},
	} {
		if tbNameEquals(tc.a, tc.b) != tc.match || tbNameEquals(tc.b, tc.a) != tc.match {
			t.Errorf("comparison of %q and %q should return %t", tc.a, tc.b, tc.match)
		}
	}
}
