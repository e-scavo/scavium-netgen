package app

import (
	"context"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
)

func TestLive558DisabledAndEnabledRejectInvalidRecoveryConfiguration(t *testing.T) {
	store, err := testfixture.Open(t, filepath.Join(t.TempDir(), "config.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	for _, enabled := range []bool{false, true} {
		for _, invalid := range []string{"chain", "confirmations"} {
			cfg := config.Defaults()
			cfg.WorkerEnabled = enabled
			cfg.ChainID = 31337
			cfg.MinConfirmations = 3
			if invalid == "chain" {
				cfg.ChainID = 0
			} else {
				cfg.MinConfirmations = 0
			}
			err := liveStartupRecovery475(context.Background(), cfg, store, emptyCanonicalRPC474{})
			if err == nil || !strings.Contains(err.Error(), "positive") {
				t.Fatalf("enabled=%v invalid=%s error=%v", enabled, invalid, err)
			}
		}
	}
}
