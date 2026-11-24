package sqlite

import (
	"context"
	"database/sql"
	"sync"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2289: two independent SQLite handles racing to acknowledge the same
// crash-surviving signed payout must never create two transaction rows.
func TestAck2289SIGKILLConcurrentAcknowledgementSinglePayout(t *testing.T) {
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
	if _, err = a.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	token, err := a.AcquireReconciliationFence(ctx, "ack2289-successor", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err = a.ReleaseReconciliationFence(ctx, *token); err != nil {
		t.Fatal(err)
	}
	var hash string
	if err = a.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	evidence := domain.Transaction{Hash: common.HexToHash(hash)}
	start := make(chan struct{})
	results := make(chan error, 2)
	var wg sync.WaitGroup
	for _, store := range []*Store{a, b} {
		wg.Add(1)
		go func(s *Store) {
			defer wg.Done()
			<-start
			c, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			results <- s.Ack(c, claim, evidence)
		}(store)
	}
	close(start)
	wg.Wait()
	close(results)
	successes := 0
	for e := range results {
		if e == nil {
			successes++
		}
	}
	if successes != 1 {
		t.Fatalf("concurrent acknowledgements: expected exactly one success, got %d", successes)
	}
	var count, unresolved int
	var status string
	var resolved sql.NullString
	if err = a.db.QueryRowContext(ctx, `SELECT count(*) FROM transactions WHERE request_id=?`, claim).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if err = a.db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&unresolved); err != nil {
		t.Fatal(err)
	}
	if err = a.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if err = a.db.QueryRowContext(ctx, `SELECT resolved_at FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&resolved); err != nil {
		t.Fatal(err)
	}
	if count != 1 || unresolved != 0 || status != "sent" || !resolved.Valid {
		t.Fatalf("partial or duplicate acknowledgement: tx=%d unresolved=%d status=%q resolved=%v", count, unresolved, status, resolved)
	}
}

// Iter2290: competing processes must both fail closed when a trigger corrupts
// the durable journal, and a subsequent race must still yield one payout.
func TestAck2290SIGKILLConcurrentCorruptionRollbackAndRetry(t *testing.T) {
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
	if _, err = a.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	token, err := a.AcquireReconciliationFence(ctx, "ack2290-successor", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err = a.ReleaseReconciliationFence(ctx, *token); err != nil {
		t.Fatal(err)
	}
	var hash string
	if err = a.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	evidence := domain.Transaction{Hash: common.HexToHash(hash)}
	if _, err = a.db.ExecContext(ctx, `CREATE TRIGGER ack2290_corrupt AFTER INSERT ON transactions BEGIN UPDATE signed_transaction_attempts SET prepared_at='2099-01-01T00:00:00Z' WHERE claim_id=NEW.request_id; END`); err != nil {
		t.Fatal(err)
	}
	race := func() int {
		start := make(chan struct{})
		results := make(chan error, 2)
		var wg sync.WaitGroup
		for _, s := range []*Store{a, b} {
			wg.Add(1)
			go func(store *Store) {
				defer wg.Done()
				<-start
				c, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				results <- store.Ack(c, claim, evidence)
			}(s)
		}
		close(start)
		wg.Wait()
		close(results)
		n := 0
		for e := range results {
			if e == nil {
				n++
			}
		}
		return n
	}
	if successes := race(); successes != 0 {
		t.Fatalf("corrupted concurrent Ack succeeded %d times", successes)
	}
	assertPendingWithoutProof320(t, a, claim)
	var count int
	if err = a.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id=?`, claim).Scan(&count); err != nil || count != 0 {
		t.Fatalf("failed Ack left transactions=%d err=%v", count, err)
	}
	if _, err = a.db.ExecContext(ctx, `DROP TRIGGER ack2290_corrupt`); err != nil {
		t.Fatal(err)
	}
	if successes := race(); successes != 1 {
		t.Fatalf("legitimate concurrent retry successes=%d want 1", successes)
	}
	if err = a.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id=?`, claim).Scan(&count); err != nil || count != 1 {
		t.Fatalf("retry transactions=%d err=%v", count, err)
	}
}

// Iter2291: even simultaneous Ack calls from separate handles must respect
// an active successor lease after SIGKILL, then allow only one payout on release.
func TestAck2291SIGKILLConcurrentSuccessorFence(t *testing.T) {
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
	if _, err = a.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	token, err := a.AcquireReconciliationFence(ctx, "ack2291-successor", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	var hash string
	if err = a.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	evidence := domain.Transaction{Hash: common.HexToHash(hash)}
	race := func() int {
		start := make(chan struct{})
		results := make(chan error, 2)
		var wg sync.WaitGroup
		for _, s := range []*Store{a, b} {
			wg.Add(1)
			go func(store *Store) {
				defer wg.Done()
				<-start
				c, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				results <- store.Ack(c, claim, evidence)
			}(s)
		}
		close(start)
		wg.Wait()
		close(results)
		n := 0
		for e := range results {
			if e == nil {
				n++
			}
		}
		return n
	}
	if n := race(); n != 0 {
		t.Fatalf("live successor lease allowed %d Ack successes", n)
	}
	assertPendingWithoutProof320(t, a, claim)
	if err = a.ReleaseReconciliationFence(ctx, *token); err != nil {
		t.Fatal(err)
	}
	if n := race(); n != 1 {
		t.Fatalf("released lease Ack successes=%d want 1", n)
	}
	var count int
	if err = a.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id=?`, claim).Scan(&count); err != nil || count != 1 {
		t.Fatalf("transaction count=%d err=%v", count, err)
	}
}
