package sqlite

import (
	"context"
	"database/sql"
	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"sync"
	"testing"
	"time"
)

// Iter2292: the process may die after committing a canonical receipt but before
// the caller sees its acknowledgement. Concurrent retries must not recreate
// evidence, resolve the signed attempt twice, or re-broadcast the payout.
func TestRecovery2292AckLostConcurrentRetryPreservesCommittedProof(t *testing.T) {
	s, claim := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	var path string
	if err := s.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	token, err := s.AcquireReconciliationFence(ctx, "acklost2292", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	rpc, err := recovery815RPC(s, claim)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 3, *token); err != nil {
		t.Fatal(err)
	}
	if rpc.sends != 0 {
		t.Fatal("unexpected payout broadcast")
	}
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
	start := make(chan struct{})
	errs := make(chan error, 2)
	sends := make(chan int, 2)
	var wg sync.WaitGroup
	for _, store := range []*Store{a, b} {
		wg.Add(1)
		go func(st *Store) {
			defer wg.Done()
			<-start
			c, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			r, e := recovery815RPC(st, claim)
			if e != nil {
				errs <- e
				sends <- -1
				return
			}
			errs <- st.InspectRecordAndResolveConfirmedFenced(c, r, claim, 3, *token)
			sends <- r.sends
		}(store)
	}
	close(start)
	wg.Wait()
	close(errs)
	close(sends)
	for e := range errs {
		if e == nil {
			t.Fatal("duplicate recovery accepted already committed proof")
		}
	}
	for n := range sends {
		if n != 0 {
			t.Fatalf("retry broadcast payout %d times", n)
		}
	}
	var proofs, txs int
	var status string
	var resolved sql.NullString
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM transactions WHERE request_id=?`, claim).Scan(&txs); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT resolved_at FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&resolved); err != nil {
		t.Fatal(err)
	}
	if proofs != 1 || txs != 1 || status != "confirmed" || !resolved.Valid {
		t.Fatalf("duplicate or partial recovery: proofs=%d txs=%d status=%q resolved=%v", proofs, txs, status, resolved)
	}
}

// Iter2293: an operator taking over an expired reconciliation lease after a
// committed confirmation must not re-run the same canonical resolution.
func TestRecovery2293AckLostSuccessorCannotReplayCommittedReceipt(t *testing.T) {
	s, claim := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	first, err := s.AcquireReconciliationFence(ctx, "acklost2293-original", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	rpc, err := recovery815RPC(s, claim)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 3, *first); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	successor, err := s.AcquireReconciliationFence(ctx, "acklost2293-successor", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if successor.Generation <= first.Generation {
		t.Fatalf("successor generation=%d original=%d", successor.Generation, first.Generation)
	}
	rpc, err = recovery815RPC(s, claim)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 3, *successor); err == nil {
		t.Fatal("successor replayed committed canonical receipt")
	}
	if rpc.sends != 0 {
		t.Fatal("successor rebroadcast payout")
	}
	var proofs, txs int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM transactions WHERE request_id=?`, claim).Scan(&txs); err != nil {
		t.Fatal(err)
	}
	if proofs != 1 || txs != 1 {
		t.Fatalf("successor mutated committed payout: proofs=%d txs=%d", proofs, txs)
	}
}

// Iter2294: the regular Ack API must not turn an already confirmed canonical
// receipt into another sent payment after the acknowledgement is lost.
func TestRecovery2294AckLostOrdinaryAckCannotOverwriteConfirmation(t *testing.T) {
	s, claim := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	token, err := s.AcquireReconciliationFence(ctx, "acklost2294", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	rpc, err := recovery815RPC(s, claim)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 3, *token); err != nil {
		t.Fatal(err)
	}
	if err := s.ReleaseReconciliationFence(ctx, *token); err != nil {
		t.Fatal(err)
	}
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	if err := s.Ack(ctx, claim, domain.Transaction{Hash: common.HexToHash(hash)}); err == nil {
		t.Fatal("ordinary Ack accepted confirmed canonical receipt")
	}
	var proofs, txs int
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM transactions WHERE request_id=?`, claim).Scan(&txs); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if proofs != 1 || txs != 1 || status != "confirmed" {
		t.Fatalf("Ack corrupted canonical proof: proofs=%d txs=%d status=%q", proofs, txs, status)
	}
}
