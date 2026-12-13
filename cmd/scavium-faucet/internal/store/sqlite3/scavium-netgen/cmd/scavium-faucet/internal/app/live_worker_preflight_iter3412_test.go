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

// A broadcast marker that appears while reconciliation runs must prevent
// the worker from authorizing the next reservation, even when RPC identity
// remains stable and the reconciliation callback reports success.
func TestWorker3412NewBroadcastBarrierDuringCallbackFailsClosed(t *testing.T) {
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
	calls := 0
	gate := liveWorkerRecoveryPreflight2782(cfg, s, &recoveredRPC3411{}, func(context.Context) error {
		calls++
		_, err := db.Exec(`INSERT INTO broadcast_inflight(id,claim_id,tx_hash) VALUES(1,'orphan','0x` + strings.Repeat("a", 64) + `')`)
		return err
	})
	err = gate(context.Background())
	if err == nil {
		t.Fatal("new durable broadcast marker authorized next reservation")
	}
	if calls != 1 {
		t.Fatalf("callback calls=%d", calls)
	}
	var markers int
	if e := db.QueryRow(`SELECT count(*) FROM broadcast_inflight`).Scan(&markers); e != nil || markers != 1 {
		t.Fatalf("durable barrier lost: count=%d err=%v", markers, e)
	}
}
