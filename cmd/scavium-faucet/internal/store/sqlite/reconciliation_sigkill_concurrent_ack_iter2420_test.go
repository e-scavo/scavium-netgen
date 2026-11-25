package sqlite

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2420: two independently opened SQLite handles racing to acknowledge the
// same crash-surviving signed attempt must not materialize two payouts. This
// exercises the actual persistence boundary, not a shared in-memory mutex.
func TestAck2420SIGKILLConcurrentIndependentHandlesNoDoublePayout(t *testing.T) {
	path, claim := setupKilledWriter1085(t)
	a, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	b, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	ctx := context.Background()
	var hash string
	if err := a.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	if _, err := a.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	winner, err := b.AcquireReconciliationFence(ctx, "ack2420-successor", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err := b.ReleaseReconciliationFence(ctx, *winner); err != nil {
		t.Fatal(err)
	}
	evidence := domain.Transaction{Hash: common.HexToHash(hash)}
	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); _ = a.Ack(ctx, claim, evidence) }()
	go func() { defer wg.Done(); _ = b.Ack(ctx, claim, evidence) }()
	wg.Wait()
	// A transient SQLITE_BUSY on both contenders is allowed; a subsequent
	// serial retry must still converge to exactly one durable payout.
	if err := a.Ack(ctx, claim, evidence); err != nil {
		var count int
		if qerr := a.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id=?`, claim).Scan(&count); qerr != nil || count != 1 {
			t.Fatalf("no successful acknowledgement after retry: %v count=%d query=%v", err, count, qerr)
		}
	}
	var count, unresolved int
	var status string
	if err := b.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id=?`, claim).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if err := b.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&unresolved); err != nil {
		t.Fatal(err)
	}
	if err := b.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if count != 1 || unresolved != 0 || status != "sent" {
		t.Fatalf("concurrent Ack persisted inconsistent payout count=%d unresolved=%d status=%q", count, unresolved, status)
	}
}

// Iter2421: independent contenders cannot acknowledge a crash-surviving
// signed attempt while a successor owns the reconciliation fence. Releasing
// that exact generation is the only transition permitting a normal Ack.
func TestAck2421SIGKILLActiveSuccessorBlocksConcurrentHandles(t *testing.T) {
	path, claim := setupKilledWriter1085(t)
	a, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	b, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	ctx := context.Background()
	var hash string
	if err := a.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	if _, err := a.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	winner, err := b.AcquireReconciliationFence(ctx, "ack2421-successor", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	evidence := domain.Transaction{Hash: common.HexToHash(hash)}
	results := make(chan error, 2)
	var wg sync.WaitGroup
	for _, store := range []*Store{a, b} {
		wg.Add(1)
		go func(s *Store) { defer wg.Done(); results <- s.Ack(ctx, claim, evidence) }(store)
	}
	wg.Wait()
	close(results)
	for err := range results {
		if err == nil {
			t.Fatal("Ack bypassed active successor fence")
		}
	}
	var count, unresolved int
	if err := a.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id=?`, claim).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if err := a.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&unresolved); err != nil {
		t.Fatal(err)
	}
	if count != 0 || unresolved != 1 {
		t.Fatalf("active fence allowed payout count=%d unresolved=%d", count, unresolved)
	}
	if err := b.ReleaseReconciliationFence(ctx, *winner); err != nil {
		t.Fatal(err)
	}
	if err := a.Ack(ctx, claim, evidence); err != nil {
		t.Fatalf("Ack after authorized release: %v", err)
	}
	if err := b.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id=?`, claim).Scan(&count); err != nil || count != 1 {
		t.Fatalf("post-release payout count=%d err=%v", count, err)
	}
}

// Iter2422: a clean restart after the competing Acks must not reopen the
// resolved signed journal or materialize another payout from a replay.
func TestAck2422SIGKILLReplayAfterRestartPreservesSinglePayout(t *testing.T) {
	path, claim := setupKilledWriter1085(t)
	ctx := context.Background()
	first, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	var hash string
	if err := first.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
		first.Close()
		t.Fatal(err)
	}
	if _, err := first.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
		first.Close()
		t.Fatal(err)
	}
	winner, err := first.AcquireReconciliationFence(ctx, "ack2422-successor", time.Minute)
	if err != nil {
		first.Close()
		t.Fatal(err)
	}
	if err := first.ReleaseReconciliationFence(ctx, *winner); err != nil {
		first.Close()
		t.Fatal(err)
	}
	evidence := domain.Transaction{Hash: common.HexToHash(hash)}
	if err := first.Ack(ctx, claim, evidence); err != nil {
		first.Close()
		t.Fatal(err)
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	_ = reopened.Ack(ctx, claim, evidence)
	var payments, unresolved int
	if err := reopened.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id=?`, claim).Scan(&payments); err != nil {
		t.Fatal(err)
	}
	if err := reopened.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&unresolved); err != nil {
		t.Fatal(err)
	}
	if payments != 1 || unresolved != 0 {
		t.Fatalf("replay after restart payments=%d unresolved=%d", payments, unresolved)
	}
}
