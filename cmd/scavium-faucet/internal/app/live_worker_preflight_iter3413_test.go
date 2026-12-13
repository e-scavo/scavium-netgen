package app

import (
	"context"
	"database/sql"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
)

// A durable marker discovered at the beginning of the next cycle must never
// be silently ignored, and an orphan marker must remain available for review.
func TestWorker3413DurableBarrierBetweenCyclesBlocksCallback(t *testing.T) {
	path := filepath.Join(t.TempDir(), "db.sqlite")
	s, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	cfg := config.Defaults()
	cfg.ChainID = 31337
	cfg.MinConfirmations = 3
	rpc := &recoveredRPC3411{}
	callbacks := 0
	gate := liveWorkerRecoveryPreflight2782(cfg, s, rpc, func(context.Context) error { callbacks++; return nil })
	if err := gate(context.Background()); err != nil {
		t.Fatalf("initial clean cycle: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO broadcast_inflight(id,claim_id,tx_hash) VALUES(1,'orphan','0x` + strings.Repeat("b", 64) + `')`); err != nil {
		t.Fatal(err)
	}
	if err := gate(context.Background()); err == nil {
		t.Fatal("orphan barrier accepted")
	}
	if callbacks != 1 {
		t.Fatalf("unexpected callback count %d", callbacks)
	}
	var markers int
	if err := db.QueryRow(`SELECT count(*) FROM broadcast_inflight`).Scan(&markers); err != nil || markers != 1 {
		t.Fatalf("barrier not durable: %d %v", markers, err)
	}
}
