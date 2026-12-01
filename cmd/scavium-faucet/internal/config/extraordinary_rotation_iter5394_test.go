package config

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"strings"
	"testing"
)

func TestExtraordinary5394TwoKeyRotationConfiguration(t *testing.T) {
	a, _, _ := ed25519.GenerateKey(rand.Reader)
	b, _, _ := ed25519.GenerateKey(rand.Reader)
	for _, tc := range []struct {
		name, primary, next string
		valid               bool
	}{
		{"disabled", "", "", true},
		{"primary-only", hex.EncodeToString(a), "", true},
		{"overlap", hex.EncodeToString(a), hex.EncodeToString(b), true},
		{"standby-without-primary", "", hex.EncodeToString(b), false},
		{"duplicate", hex.EncodeToString(a), hex.EncodeToString(a), false},
		{"duplicate-uppercase", hex.EncodeToString(a), strings.ToUpper(hex.EncodeToString(a)), false},
		{"invalid-next", hex.EncodeToString(a), "not-a-key", false},
		{"private-key-next", hex.EncodeToString(a), strings.Repeat("f", 128), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg, err := FromEnv(func(key string) string {
				switch key {
				case EnvExtraordinaryApproverPublicKey:
					return tc.primary
				case EnvExtraordinaryApproverNextPublicKey:
					return tc.next
				}
				return ""
			})
			if err != nil {
				t.Fatal(err)
			}
			if cfg.ExtraordinaryApproverNextPublicKey != tc.next {
				t.Fatal("standby lost")
			}
			if got := cfg.Validate() == nil; got != tc.valid {
				t.Fatalf("valid=%v want=%v", got, tc.valid)
			}
		})
	}
}
