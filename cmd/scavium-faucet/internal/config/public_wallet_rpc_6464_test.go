package config

import (
	"strings"
	"testing"
)

func TestWalletPublicRPCCfg6464(t *testing.T) {
	good := []string{"https://rpc.example.org", "https://rpc.example.org/evm"}
	for _, raw := range good {
		t.Run("valid_"+raw, func(t *testing.T) {
			cfg := Defaults()
			cfg.WalletPublicRPCURL = raw
			if err := cfg.Validate(); err != nil {
				t.Fatalf("valid public wallet RPC: %v", err)
			}
			env, err := FromEnv(func(key string) string {
				if key == EnvWalletPublicRPCURL {
					return raw
				}
				return ""
			})
			if err != nil || env.WalletPublicRPCURL != raw {
				t.Fatalf("environment did not preserve opt-in RPC: %v", err)
			}
		})
	}
	for _, raw := range []string{"http://rpc.example.org", "https://user:pass@rpc.example.org", "https://rpc.example.org?token=hidden", "https://rpc.example.org/#secret", "https://localhost:443", "https://127.0.0.1", "https://10.1.2.3", "https://rpc.example.local", "ftp://rpc.example.org", "https://rpc.example.org:0", "https://rpc.example.org:65536", "https://rpc.example.org/path#x", " https://rpc.example.org"} {
		t.Run("reject_"+raw, func(t *testing.T) {
			cfg := Defaults()
			cfg.WalletPublicRPCURL = raw
			if err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), EnvWalletPublicRPCURL) {
				t.Fatalf("unsafe public RPC permitted: %q, err=%v", raw, err)
			}
		})
	}
	c := Defaults()
	c.RPCURL = "https://private:secret@backend.internal/secret?token=hidden"
	// A private sender RPC is never a fallback for public wallet config.
	if c.WalletPublicRPCURL != "" {
		t.Fatal("sender RPC was copied into public wallet config")
	}
}
