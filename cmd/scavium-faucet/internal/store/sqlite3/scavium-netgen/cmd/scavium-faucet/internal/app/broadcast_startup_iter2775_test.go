package app

import (
	"context"
	"database/sql"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/config"

	_ "modernc.org/sqlite"
)

// Iter2775: a malformed orphan barrier must be rejected before consulting
// an external RPC node, including when the worker is enabled at startup.
func TestStartup2775CorruptBarrierFailsBeforeRPC(t *testing.T) {
	path := filepath.Join(t.TempDir(), "startup.db")
	store, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = db.Exec(`INSERT INTO broadcast_inflight(id,claim_id,tx_hash) VALUES(1,'orphan','0x123')`); err != nil {
		t.Fatal(err)
	}
	cfg := config.Defaults()
	cfg.WorkerEnabled = true
	cfg.ChainID = 31337
	cfg.MinConfirmations = 3
	// The wrong-chain client would produce a different error if ChainID were
	// contacted before the durable marker validation.
	err = liveStartupRecovery475(context.Background(), cfg, store, wrongChainStartup2771{})
	if err == nil || !strings.Contains(err.Error(), "corrupt startup RPC barrier identity") {
		t.Fatalf("unexpected recovery outcome: %v", err)
	}
	var n int
	if err = db.QueryRow(`SELECT count(*) FROM broadcast_inflight`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("marker changed: %d %v", n, err)
	}
}
