package sqlite

import (
	"context"
	"fmt"
	"math/big"
	"sync"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// A real process dies with a durable observation. Independent successor handles
// race for its expired lease, and only the elected successor may resolve it.
func TestFence1076CrashedObserverConcurrentSuccessors(t *testing.T) {
	old, id := setupSendingRPC235(t)
	ctx := context.Background()
	var path string
	if err := old.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	old.Close()
	runFence1074Crash(t, path, id)
	seed, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer seed.Close()
	if _, err := seed.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	const count = 5
	type result struct {
		token *ReconciliationFence
		err   error
	}
	out := make(chan result, count)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < count; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			s, err := Open(path)
			if err != nil {
				out <- result{err: err}
				return
			}
			defer s.Close()
			<-start
			token, err := s.AcquireReconciliationFence(ctx, fmt.Sprintf("successor-1076-%d", i), time.Minute)
			out <- result{token, err}
		}(i)
	}
	close(start)
	wg.Wait()
	close(out)
	var winner *ReconciliationFence
	for r := range out {
		if r.err == nil {
			if winner != nil {
				t.Fatal("multiple lease winners")
			}
			winner = r.token
		}
	}
	if winner == nil {
		t.Fatal("no lease winner")
	}
	var hash string
	if err := seed.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	rpc := &reconciliationRPC86{chainID: 31337, height: 110, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	if err := seed.InspectRecordAndResolveConfirmedFenced(ctx, rpc, id, 3, *winner); err != nil {
		t.Fatal(err)
	}
	assertSingleConfirmation1076(t, seed, id)
	if rpc.sends != 0 {
		t.Fatal("retransmitted payment")
	}
}

func assertSingleConfirmation1076(t *testing.T, s *Store, id string) {
	t.Helper()
	var status string
	if err := s.db.QueryRow(`SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil || status != "confirmed" {
		t.Fatalf("status %q: %v", status, err)
	}
	var proofs int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, id).Scan(&proofs); err != nil || proofs != 1 {
		t.Fatalf("proofs %d: %v", proofs, err)
	}
}

// A stale process that survives takeover must not commit the observation it
// recorded before the new owner took control, even after the new owner commits.
func TestFence1077StaleObserverAfterSuccessorCommit(t *testing.T) {
	old, id := setupSendingRPC235(t)
	defer old.Close()
	ctx := context.Background()
	var path string
	if err := old.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	next, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer next.Close()
	token, err := old.AcquireReconciliationFence(ctx, "old-1077", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	var hash string
	if err := old.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	rpc := &reconciliationRPC86{chainID: 31337, height: 110, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	observed, oid, err := old.inspectAndRecordSendingObservationWithID(ctx, rpc, id, 3, *token)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := next.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	successor, err := next.AcquireReconciliationFence(ctx, "new-1077", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err := next.InspectRecordAndResolveConfirmedFenced(ctx, rpc, id, 3, *successor); err != nil {
		t.Fatal(err)
	}
	if err := old.resolveRecordedConfirmedInspection322(ctx, rpc, id, 3, *token, observed, oid); err == nil {
		t.Fatal("stale owner committed after successor")
	}
	assertSingleConfirmation1076(t, next, id)
	if rpc.sends != 0 {
		t.Fatal("retransmitted payment")
	}
}
