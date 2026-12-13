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

// 6454: reuse the same real SQLite stranded sending state in BOTH the worker
// startup and each-poll recovery. Neither path may turn a missing marker into
// a reservation or continue after a failed canonical preflight.
func TestLiveRecovery6454StrandedSendingCannotStartOrPoll(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "sending.db")
	s, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES('sending-6454','0x1111111111111111111111111111111111111111','1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	cfg := config.Defaults()
	cfg.MinConfirmations = 3
	rpc := emptyCanonicalRPC474{}
	for _, enabled := range []bool{false, true} {
		cfg.WorkerEnabled = enabled
		if err := liveStartupRecovery475(ctx, cfg, s, rpc); err == nil {
			t.Fatalf("worker enabled=%v accepted stranded reservation", enabled)
		}
	}
	cfg.WorkerEnabled = true
	canonical, err := liveRecoveryCallback472(cfg, s, rpc)
	if err != nil {
		t.Fatal(err)
	}
	if err := liveWorkerRecoveryPreflight2782(cfg, s, rpc, canonical)(ctx); err == nil {
		t.Fatal("worker poll authorized with stranded sending reservation")
	}
	var status string
	if err := db.QueryRowContext(ctx, "SELECT status FROM requests WHERE id='sending-6454'").Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "sending" {
		t.Fatalf("failed recovery altered claim status: %q", status)
	}
	pending, err := s.UnresolvedSignedTransactionCount(ctx)
	if err != nil || pending != 0 {
		t.Fatalf("signed evidence created by preflight: %d / %v", pending, err)
	}
	barrier, err := s.HasDurableBroadcastBarrier2770(ctx)
	if err != nil || barrier {
		t.Fatalf("RPC marker created by preflight: %v / %v", barrier, err)
	}
	if _, err := s.InspectSendingRecoveryEvidence(ctx); err != nil && !strings.Contains(err.Error(), "sending") {
		t.Fatalf("failed inventory: %v", err)
	}
}
