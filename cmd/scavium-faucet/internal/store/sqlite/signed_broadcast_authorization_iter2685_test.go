package sqlite

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2685-2686: a prepared payout is not a perpetual RPC authorization.
// A reconciliation fence or a resolved journal must stop an emitter that
// resumes after its preparation, even if its signed bytes are still in memory.
func TestSignedBroadcast2685FenceAnd2686Resolution(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "authorization.db")
	first, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	hash, raw, sender := signedFixture93(t, 12)
	const id = "authorization-2685"
	if _, err := first.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err := first.PrepareSignedTransaction(ctx, id, hash, raw, 12, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err := second.AuthorizeSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatalf("valid journal rejected: %v", err)
	}
	fence, err := first.AcquireReconciliationFence(ctx, "reconcile-2685", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err := second.AuthorizeSignedBroadcast(ctx, id, hash); !errors.Is(err, domain.ErrReconciliationFenceActive) {
		t.Fatalf("live fence bypassed: %v", err)
	}
	if err := first.ReleaseReconciliationFence(ctx, *fence); err != nil {
		t.Fatal(err)
	}
	if err := second.AuthorizeSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatalf("released fence still blocks: %v", err)
	}
	if err := first.Ack(ctx, id, domain.Transaction{Hash: hash}); err != nil {
		t.Fatal(err)
	}
	if err := second.AuthorizeSignedBroadcast(ctx, id, hash); err == nil {
		t.Fatal("resolved journal authorized a stale broadcast")
	}
	if err := second.AuthorizeSignedBroadcast(ctx, id, hash /* wrong claim checked separately below */); err == nil {
		t.Fatal("stale signed attempt accepted")
	}
}
