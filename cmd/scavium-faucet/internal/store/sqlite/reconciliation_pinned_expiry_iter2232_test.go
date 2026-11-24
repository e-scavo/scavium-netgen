package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum"
	"testing"
	"time"
)

// Iter2232: a delayed publication from an earlier heartbeat must not
// roll the token expiry backwards after the batch observed a renewal.
// A later restoration must not resurrect the batch.
func TestRecovery2232PinnedTokenRejectsExpiryRollback(t *testing.T) {
	initial := ReconciliationFence{Owner: "expiry-2232", Generation: 31, ExpiresAt: time.Now().Add(time.Minute)}
	renewed := initial
	renewed.ExpiresAt = renewed.ExpiresAt.Add(time.Minute)
	values := []ReconciliationFence{initial, renewed, initial, renewed}
	calls := 0
	pinned := pinnedRecoveryToken2228(func() ReconciliationFence {
		v := values[calls]
		calls++
		return v
	}, initial.Owner, initial.Generation)
	if got := pinned(); !got.ExpiresAt.Equal(initial.ExpiresAt) {
		t.Fatalf("initial: %+v", got)
	}
	if got := pinned(); !got.ExpiresAt.Equal(renewed.ExpiresAt) {
		t.Fatalf("renewal: %+v", got)
	}
	if got := pinned(); got.Generation != 0 {
		t.Fatalf("rollback accepted: %+v", got)
	}
	if got := pinned(); got.Generation != 0 || calls != 3 {
		t.Fatalf("resurrected: %+v calls=%d", got, calls)
	}
}

// Iter2233: a zero-expiry token with a matching owner/generation must not
// be returned as valid authority, and cannot be repaired by the provider.
func TestRecovery2233PinnedTokenRejectsMissingExpiry(t *testing.T) {
	initial := ReconciliationFence{Owner: "expiry-2233", Generation: 32, ExpiresAt: time.Now().Add(time.Minute)}
	malformed := initial
	malformed.ExpiresAt = time.Time{}
	calls := 0
	pinned := pinnedRecoveryToken2228(func() ReconciliationFence {
		calls++
		if calls == 1 {
			return malformed
		}
		return initial
	}, initial.Owner, initial.Generation)
	if got := pinned(); got.Generation != 0 {
		t.Fatalf("zero expiry accepted: %+v", got)
	}
	if got := pinned(); got.Generation != 0 || calls != 1 {
		t.Fatalf("malformed token restored: %+v calls=%d", got, calls)
	}
}

// Iter2234: exercise expiry rollback through the real SQLite signed-journal
// recovery. The provider publishes a renewal at the first post-snapshot
// check, then returns the older token before any chain RPC. No claim may be
// resolved or retransmitted and the error must remain fail-closed.
func TestRecovery2234BatchRejectsExpiryRollbackBeforeRPC(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	token, err := s.AcquireReconciliationFence(ctx, "expiry-2234", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	rpc := &reconciliationRPC86{chainID: 31337, height: 102, receiptErr: ethereum.NotFound}
	_, err = s.reconcileConfirmedSignedTransactionsWithToken2169(ctx, rpc, 3, func() ReconciliationFence {
		calls++
		if calls == 1 {
			return *token
		}
		if calls == 2 {
			renewed, renewErr := s.RenewReconciliationFence(ctx, *token, time.Minute)
			if renewErr != nil {
				t.Fatalf("renew fence: %v", renewErr)
			}
			return *renewed
		}
		return *token
	}, 1)
	if err == nil {
		t.Fatal("batch accepted a rollback of the published lease expiry")
	}
	if rpc.sends != 0 {
		t.Fatal("broadcast during stale authority")
	}
	var status string
	if e := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); e != nil || status != "sending" {
		t.Fatalf("claim changed: %q %v", status, e)
	}
}
