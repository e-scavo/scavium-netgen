package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
)

// The very first callback after the validated initial token must not
// regress expiry, even when the stale token is still live in SQLite.
func TestRecovery2243InitialExpiryRollback(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	old, err := s.AcquireReconciliationFence(ctx, "initial-2243", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	fresh, err := s.RenewReconciliationFence(ctx, *old, 2*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	rpc := &reconciliationRPC86{chainID: 31337, height: 102, receiptErr: ethereum.NotFound}
	summary, err := s.reconcileConfirmedSignedTransactionsWithToken2169(ctx, rpc, 3, func() ReconciliationFence {
		calls++
		if calls == 2 {
			return *old
		}
		return *fresh
	}, 1)
	if err == nil || summary.Inspected != 0 || calls != 2 || rpc.sends != 0 {
		t.Fatalf("summary=%+v calls=%d sends=%d err=%v", summary, calls, rpc.sends, err)
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("status=%q err=%v", status, err)
	}
	// A new invocation with the valid token remains legitimate.
	summary, err = s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpc, 3, *fresh, 1)
	if err != nil || summary.Inspected != 1 || summary.Unresolved != 1 || summary.Resolved != 0 {
		t.Fatalf("fresh invocation: %+v %v", summary, err)
	}
}
