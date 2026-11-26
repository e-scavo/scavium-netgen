package sqlite

import (
	"context"
	"testing"
	"time"
)

// Iter2856: operator-facing recovery must reject ambiguous claim identifiers
// before any chain RPC or durable observation. In particular, a caller must
// not silently normalize a whitespace-wrapped ID to a different claim.
func TestRecovery2856RejectsWhitespaceClaimBeforeRPC(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "whitespace-2856", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	rpc := &reconciliationRPC86{chainID: 31337}
	for _, bad := range []string{" " + id, id + " ", "\t" + id} {
		if _, err := s.InspectUnresolvedSendingOnChain(ctx, rpc, bad, 3); err == nil {
			t.Fatalf("inspection accepted %q", bad)
		}
		if err := s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, bad, 3, *fence); err == nil {
			t.Fatalf("recovery accepted %q", bad)
		}
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("claim mutated: %q %v", status, err)
	}
}
