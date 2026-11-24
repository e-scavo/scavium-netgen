package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum"
	"testing"
	"time"
)

// Iter2228: an observed authority handoff must be sticky, even if an
// untrusted provider later returns the original token (ABA). No subsequent
// provider call may resurrect the original batch or hide the first loss.
func TestRecovery2228PinnedTokenRejectsABARestoration(t *testing.T) {
	original := ReconciliationFence{Owner: "original-2228", Generation: 17, ExpiresAt: time.Now().Add(time.Minute)}
	successor := original
	successor.Owner = "successor-2228"
	values := []ReconciliationFence{original, successor, original}
	calls := 0
	pinned := pinnedRecoveryToken2228(func() ReconciliationFence {
		v := values[calls]
		calls++
		return v
	}, original.Owner, original.Generation)
	if got := pinned(); got.Owner != original.Owner || got.Generation != original.Generation {
		t.Fatalf("initial token rejected: %+v", got)
	}
	if got := pinned(); got.Generation != 0 {
		t.Fatalf("successor accepted: %+v", got)
	}
	if got := pinned(); got.Generation != 0 {
		t.Fatalf("original token resurrected: %+v", got)
	}
	if calls != 2 {
		t.Fatalf("provider called after authority was lost: %d", calls)
	}
}

// Iter2229: expiry renewal within the same generation remains legitimate,
// while a generation-only takeover is irrevocable.
func TestRecovery2229PinnedTokenAllowsRenewalButNotGenerationABA(t *testing.T) {
	initial := ReconciliationFence{Owner: "original-2229", Generation: 42, ExpiresAt: time.Now().Add(time.Minute)}
	renewed := initial
	renewed.ExpiresAt = initial.ExpiresAt.Add(time.Minute)
	changed := renewed
	changed.Generation++
	values := []ReconciliationFence{initial, renewed, changed, renewed}
	calls := 0
	pinned := pinnedRecoveryToken2228(func() ReconciliationFence { v := values[calls]; calls++; return v }, initial.Owner, initial.Generation)
	if got := pinned(); got.Generation != 42 {
		t.Fatalf("initial rejected: %+v", got)
	}
	if got := pinned(); !got.ExpiresAt.Equal(renewed.ExpiresAt) {
		t.Fatalf("renewal rejected: %+v", got)
	}
	if got := pinned(); got.Generation != 0 {
		t.Fatalf("generation takeover accepted: %+v", got)
	}
	if got := pinned(); got.Generation != 0 || calls != 3 {
		t.Fatalf("generation restored: %+v calls=%d", got, calls)
	}
}

// Iter2230: exercise the public batch's internal provider seam with an
// actual SQLite lease and signed journal. The successor token must be
// rejected before RPC and must not alter the durable sending claim.
func TestRecovery2230BatchRejectsProviderHandoffBeforeRPC(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	token, err := s.AcquireReconciliationFence(ctx, "original-2230", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	successor := *token
	successor.Owner = "successor-2230"
	calls := 0
	rpc := &reconciliationRPC86{chainID: 31337, height: 102, receiptErr: ethereum.NotFound}
	_, err = s.reconcileConfirmedSignedTransactionsWithToken2169(ctx, rpc, 3, func() ReconciliationFence {
		calls++
		if calls == 1 {
			return *token
		}
		return successor
	}, 1)
	if err == nil {
		t.Fatal("accepted provider ownership handoff")
	}
	if rpc.sends != 0 {
		t.Fatal("broadcast on lost authority")
	}
	var status string
	if e := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); e != nil || status != "sending" {
		t.Fatalf("claim changed: %q %v", status, e)
	}
}

// Iter2231: a heartbeat that refreshes only the expiry is still usable by
// the real bounded recovery, not just the isolated pinned-token helper.
func TestRecovery2231BatchAcceptsSameGenerationRenewedToken(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	token, err := s.AcquireReconciliationFence(ctx, "original-2231", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	rpc := &reconciliationRPC86{chainID: 31337, height: 102, receiptErr: ethereum.NotFound}
	calls := 0
	summary, err := s.reconcileConfirmedSignedTransactionsWithToken2169(ctx, rpc, 3, func() ReconciliationFence {
		calls++
		return *token
	}, 1)
	if err != nil || summary.Inspected != 1 || summary.Unresolved != 1 || summary.Resolved != 0 {
		t.Fatalf("summary=%+v err=%v", summary, err)
	}
	if calls < 2 || rpc.sends != 0 {
		t.Fatalf("callbacks=%d broadcasts=%d", calls, rpc.sends)
	}
	var status string
	if e := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); e != nil || status != "sending" {
		t.Fatalf("claim changed: %q %v", status, e)
	}
}
