package config

import (
	"strings"
	"testing"
)

func TestConfig5427TrustedProxyIsSingleLiteralAddress(t *testing.T) {
	for _, tc := range []struct {
		name, ip string
		valid    bool
	}{
		{"unset", "", true}, {"ipv4", "127.0.0.1", true}, {"ipv6", "2001:db8::1", true},
		{"hostname", "localhost", false}, {"ipv4-cidr", "127.0.0.0/8", false},
		{"ipv6-cidr", "2001:db8::/64", false}, {"hostport", "127.0.0.1:8080", false},
		{"bracketed", "[::1]", false}, {"ip-list", "127.0.0.1,::1", false},
		{"space", "127.0.0.1 ", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := Defaults()
			cfg.TrustedProxy = tc.ip
			err := cfg.Validate()
			if tc.valid && err != nil {
				t.Fatalf("valid config rejected: %v", err)
			}
			if !tc.valid && (err == nil || !strings.Contains(err.Error(), EnvTrustedProxy)) {
				t.Fatalf("invalid trusted proxy accepted or misdiagnosed: %v", err)
			}
		})
	}
}

// The runtime loader must reject an invalid trust boundary before starting
// the server; direct Config.Validate coverage alone is insufficient.
func TestConfig5428LoadFromEnvRejectsInvalidTrustedProxy(t *testing.T) {
	for _, tc := range []struct {
		value string
		valid bool
	}{
		{"localhost", false}, {"127.0.0.1,::1", false}, {"10.0.0.0/8", false},
		{"127.0.0.1", true}, {"::1", true}, {"", true},
	} {
		t.Run(tc.value, func(t *testing.T) {
			t.Setenv(EnvTrustedProxy, tc.value)
			cfg, err := LoadFromEnv()
			if tc.valid {
				if err != nil {
					t.Fatalf("valid config rejected: %v", err)
				}
				if cfg.TrustedProxy != tc.value {
					t.Fatalf("proxy %q want %q", cfg.TrustedProxy, tc.value)
				}
			} else if err == nil || !strings.Contains(err.Error(), EnvTrustedProxy) {
				t.Fatalf("invalid proxy accepted or not diagnosed: %v", err)
			}
		})
	}
}
