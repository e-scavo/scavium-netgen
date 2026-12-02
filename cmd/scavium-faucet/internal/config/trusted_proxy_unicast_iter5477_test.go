package config

import (
	"strings"
	"testing"
)

func TestTrustedProxy5477StartupRequiresUsableUnicast(t *testing.T) {
	cases := []struct {
		addr  string
		valid bool
	}{
		{"0.0.0.0", false}, {"::", false}, {"224.0.0.1", false},
		{"239.255.255.250", false}, {"ff02::1", false}, {"255.255.255.255", false},
		{"127.0.0.1", true}, {"192.0.2.10", true}, {"2001:db8::10", true}, {"::ffff:127.0.0.1", true},
	}
	for _, tc := range cases {
		t.Run(tc.addr, func(t *testing.T) {
			cfg := Defaults()
			cfg.TrustedProxy = tc.addr
			err := cfg.Validate()
			if !tc.valid && (err == nil || !strings.Contains(err.Error(), EnvTrustedProxy)) {
				t.Fatalf("unusable trusted proxy %q allowed: %v", tc.addr, err)
			}
			if tc.valid && err != nil {
				t.Fatalf("usable trusted proxy %q rejected: %v", tc.addr, err)
			}
		})
	}
}

// A production deployment reads the proxy from its environment. The startup
// loader, not merely an isolated Config.Validate call, must reject bad peers.
func TestTrustedProxy5479EnvironmentLoaderRejectsUnusablePeer(t *testing.T) {
	for _, tc := range []struct {
		addr  string
		valid bool
	}{
		{"0.0.0.0", false}, {"::", false}, {"ff05::2", false}, {"255.255.255.255", false},
		{"127.0.0.1", true}, {"2001:db8::1", true},
	} {
		t.Run(tc.addr, func(t *testing.T) {
			t.Setenv(EnvTrustedProxy, tc.addr)
			cfg, err := LoadFromEnv()
			if tc.valid {
				if err != nil || cfg.TrustedProxy != tc.addr {
					t.Fatalf("valid peer not loaded: %v / %q", err, cfg.TrustedProxy)
				}
			} else if err == nil || !strings.Contains(err.Error(), EnvTrustedProxy) {
				t.Fatalf("unusable peer admitted by environment loader: %v", err)
			}
		})
	}
}
