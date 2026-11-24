package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/core/types"
	"math/big"
	"strings"
	"testing"
	"time"
)

// Iter2184: a handoff during the journal snapshot must be rejected at the
// snapshot boundary, not deferred until the first claim's RPC inspection.
func TestFencedBatch2184RejectsHandoffAfterJournalSnapshot(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	first, err := s.AcquireReconciliationFence(ctx, "snapshot-first-2184", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	rpc := &reconciliationRPC86{chainID: 31337, height: 110, header: &types.Header{Number: big.NewInt(100)}}
	calls := 0
	provider := func() ReconciliationFence {
		calls++
		if calls == 2 {
			if err := s.ReleaseReconciliationFence(ctx, *first); err != nil {
				t.Errorf("release: %v", err)
				return ReconciliationFence{}
			}
			next, err := s.AcquireReconciliationFence(ctx, "snapshot-successor-2184", time.Minute)
			if err != nil {
				t.Errorf("acquire: %v", err)
				return ReconciliationFence{}
			}
			return *next
		}
		return *first
	}
	_, err = s.reconcileConfirmedSignedTransactionsWithToken2169(ctx, rpc, 3, provider, 10)
	if err == nil || !strings.Contains(err.Error(), "journal snapshot") {
		t.Fatalf("expected snapshot fencing rejection, got %v", err)
	}
	if calls != 2 {
		t.Fatalf("expected rejection at snapshot boundary, calls=%d", calls)
	}
	if rpc.sends != 0 {
		t.Fatal("recovery broadcasted")
	}
	assertPendingWithoutProof320(t, s, id)
}

// Iter2185: verify that a different SQLite connection can revoke and replace
// the original owner's lease while the batch is between persisted reads.
func TestFencedBatch2185RejectsOtherConnectionHandoff(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	var seq int
	var dbName, path string
	if err := s.db.QueryRowContext(ctx, "PRAGMA database_list").Scan(&seq, &dbName, &path); err != nil {
		t.Fatal(err)
	}
	if path == "" {
		t.Skip("fixture uses non-file SQLite database")
	}
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	first, err := s.AcquireReconciliationFence(ctx, "first-2185", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	rpc := &reconciliationRPC86{chainID: 31337, height: 110, header: &types.Header{Number: big.NewInt(100)}}
	calls := 0
	provider := func() ReconciliationFence {
		calls++
		if calls == 2 {
			if err := second.ReleaseReconciliationFence(ctx, *first); err != nil {
				t.Errorf("second connection release: %v", err)
				return ReconciliationFence{}
			}
			next, err := second.AcquireReconciliationFence(ctx, "successor-2185", time.Minute)
			if err != nil {
				t.Errorf("second connection acquire: %v", err)
				return ReconciliationFence{}
			}
			return *next
		}
		return *first
	}
	_, err = s.reconcileConfirmedSignedTransactionsWithToken2169(ctx, rpc, 3, provider, 10)
	if err == nil || !strings.Contains(err.Error(), "journal snapshot") {
		t.Fatalf("expected snapshot fencing rejection, got %v", err)
	}
	if calls != 2 {
		t.Fatalf("expected rejection before RPC, calls=%d", calls)
	}
	if rpc.sends != 0 {
		t.Fatal("recovery broadcasted")
	}
	assertPendingWithoutProof320(t, s, id)
}
