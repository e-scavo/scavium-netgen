package iputil

import "testing"

func TestRealIP5297BracketedIPv6WithoutPort(t *testing.T) {
	for _, tc := range []struct{ remote, trusted, xff, want string }{
		{"[2001:0db8::1]", "", "198.51.100.55", "2001:db8::1"},
		{"[::1]", "::1", "198.51.100.55", "198.51.100.55"},
		{"[2001:db8::1]", "::1", "198.51.100.55", "2001:db8::1"},
		{"[invalid]", "::1", "198.51.100.55", "[invalid]"},
		{"[::ffff:192.0.2.9]", "", "198.51.100.55", "192.0.2.9"},
	} {
		r := newRequest(tc.remote, tc.xff, "")
		if got := RealIP(r, tc.trusted); got != tc.want {
			t.Errorf("remote=%q trusted=%q: got %q want %q", tc.remote, tc.trusted, got, tc.want)
		}
	}
}
