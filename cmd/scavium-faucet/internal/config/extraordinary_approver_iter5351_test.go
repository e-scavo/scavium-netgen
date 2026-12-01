package config

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"strings"
	"testing"
)

func TestExtraordinaryApprover5351ConfigurationFailClosed(t *testing.T) {
	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, value string
		valid       bool
	}{
		{"disabled", "", true},
		{"valid", hex.EncodeToString(pub), true},
		{"truncated", hex.EncodeToString(pub[:31]), false},
		{"private-key-size", strings.Repeat("e", 128), false},
		{"non-hex", strings.Repeat("g", 64), false},
		{"prefix", "0x" + hex.EncodeToString(pub), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg, err := FromEnv(func(key string) string {
				if key == EnvExtraordinaryApproverPublicKey {
					return tc.value
				}
				return ""
			})
			if err != nil {
				t.Fatal(err)
			}
			if cfg.ExtraordinaryApproverPublicKey != tc.value {
				t.Fatal("public key value lost")
			}
			if got := cfg.Validate() == nil; got != tc.valid {
				t.Fatalf("valid=%v want=%v", got, tc.valid)
			}
		})
	}
}
