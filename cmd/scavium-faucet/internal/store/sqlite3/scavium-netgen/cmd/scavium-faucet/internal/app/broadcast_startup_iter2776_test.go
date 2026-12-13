package app

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/config"

	_ "modernc.org/sqlite"
)

// Iter2776: a syntactically valid orphan marker must not trigger external RPC.
// Unlike the malformed marker from 2775, this one passes the marker gate.
func TestStartup2776ValidOrphanFailsBeforeRPC(t *testing.T) {
	path := filepath.Join(t.TempDir(), "orphan.db")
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
	hash := fmt.Sprintf("0x%064x", 123)
	if _, err = db.Exec(`INSERT INTO broadcast_inflight(id,claim_id,tx_hash) VALUES(1,'orphan',?)`, hash); err != nil {
		t.Fatal(err)
	}
	cfg := config.Defaults()
	cfg.WorkerEnabled = true
	cfg.ChainID = 31337
	cfg.MinConfirmations = 3
	err = liveStartupRecovery475(context.Background(), cfg, store, wrongChainStartup2771{})
	if err == nil || !strings.Contains(err.Error(), "lacks verified pending sending journal") {
		t.Fatalf("orphan preflight did not block before wrong-network RPC: %v", err)
	}
	var n int
	if err = db.QueryRow(`SELECT count(*) FROM broadcast_inflight`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("marker modified: %d %v", n, err)
	}
}
