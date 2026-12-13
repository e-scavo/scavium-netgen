package sqlite

import (
	"context"
	"errors"
	"github.com/ethereum/go-ethereum/common"
	"path/filepath"
	"testing"
)

// Iter2460-2461: cancellation after the signed INSERT, before commit, must
// leave no signed journal. A distinct connection can subsequently prepare
// the same signed identity exactly once; a duplicate must be refused.
func TestSignedPrepare2460CanceledBeforeCommitRecovery(t *testing.T) {
	path := filepath.Join(t.TempDir(), "signed.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	claim := "prepare-2460"
	_, err = s.db.ExecContext(ctx, `INSERT INTO requests (id,address,amount_wei,status,created_at,updated_at) VALUES (?, ?, '1', 'sending', '2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, claim, common.HexToAddress("0x1234").Hex())
	if err != nil {
		t.Fatal(err)
	}
	hash, raw, sender := signedFixture93(t, 7)
	cancelCtx, cancel := context.WithCancel(ctx)
	reached := false
	cancelCtx = context.WithValue(cancelCtx, signedPrepareCheckpointKey2460{}, func(stage string) {
		if stage != "precommit" {
			t.Fatalf("unexpected checkpoint %s", stage)
		}
		reached = true
		cancel()
	})
	err = s.PrepareSignedTransaction(cancelCtx, claim, hash, raw, 7, sender, 31337)
	if !reached || !errors.Is(err, context.Canceled) {
		t.Fatalf("checkpoint=%v err=%v", reached, err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	successor, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer successor.Close()
	count, err := successor.UnresolvedSignedTransactionCount(ctx)
	if err != nil || count != 0 {
		t.Fatalf("rolled back journal: count=%d err=%v", count, err)
	}
	if err = successor.PrepareSignedTransaction(ctx, claim, hash, raw, 7, sender, 31337); err != nil {
		t.Fatalf("successor: %v", err)
	}
	count, err = successor.UnresolvedSignedTransactionCount(ctx)
	if err != nil || count != 1 {
		t.Fatalf("successor journal count=%d err=%v", count, err)
	}
	if err = successor.PrepareSignedTransaction(ctx, claim, hash, raw, 7, sender, 31337); err == nil {
		t.Fatal("duplicate signed preparation allowed")
	}
}
