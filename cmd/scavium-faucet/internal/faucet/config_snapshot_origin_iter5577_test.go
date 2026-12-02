package faucet

import (
	"testing"
)

// The CORS and Wallet origin lists are also part of a live service's
// security configuration, not arrays controlled by the original caller.
func TestIter5577RuntimeSecurityOriginListsAreSnapshots(t *testing.T) {
	for _, persistent := range []bool{false, true} {
		name := "memory"
		if persistent {
			name = "persistent"
		}
		t.Run(name, func(t *testing.T) {
			cfg := testConfig()
			cfg.RPCSecondaryURLs = []string{"https://rpc.original.test"}
			cfg.CORSAllowedOrigins = []string{"https://console.original.test"}
			cfg.WalletAllowedOrigins = []string{"https://wallet.original.test"}
			if persistent {
				service := NewPersistentReadService(cfg, nil, nil, nil)
				cfg.RPCSecondaryURLs[0] = "https://rpc.attacker.test"
				cfg.CORSAllowedOrigins[0] = "https://console.attacker.test"
				cfg.WalletAllowedOrigins[0] = "https://wallet.attacker.test"
				if service.cfg.RPCSecondaryURLs[0] != "https://rpc.original.test" || service.cfg.CORSAllowedOrigins[0] != "https://console.original.test" || service.cfg.WalletAllowedOrigins[0] != "https://wallet.original.test" {
					t.Fatal("external caller changed running service endpoint/origin policy")
				}
			} else {
				service := NewInMemoryReadService(cfg)
				cfg.RPCSecondaryURLs[0] = "https://rpc.attacker.test"
				cfg.CORSAllowedOrigins[0] = "https://console.attacker.test"
				cfg.WalletAllowedOrigins[0] = "https://wallet.attacker.test"
				if service.cfg.RPCSecondaryURLs[0] != "https://rpc.original.test" || service.cfg.CORSAllowedOrigins[0] != "https://console.original.test" || service.cfg.WalletAllowedOrigins[0] != "https://wallet.original.test" {
					t.Fatal("external caller changed running service endpoint/origin policy")
				}
			}
		})
	}
}
