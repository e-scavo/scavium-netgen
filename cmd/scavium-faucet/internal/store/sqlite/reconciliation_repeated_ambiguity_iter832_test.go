package sqlite

import (
	"context"
	"testing"
	"time"
)

// Each operator retry records its own durable diagnostic observation, but
// ambiguous canonical evidence must not confirm or broadcast a payout.
// Only a later stable inspection may resolve the original signed attempt.
func TestFencedRecovery832RepeatedAmbiguityThenStableEvidence(t *testing.T) {
	for _, mode := range []string{"receipt-missing", "receipt-rpc-error", "header-missing", "header-rpc-error", "header-reorg"} {
		t.Run(mode, func(t *testing.T) {
			s, claim, base := recoveryFixture817(t)
			defer s.Close()
			ctx := context.Background()
			fence, err := s.AcquireReconciliationFence(ctx, "repeat-ambiguity-832", time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			for attempt := 0; attempt < 3; attempt++ {
				rpc := &secondReadFaultRPC829{reconciliationRPC86: base, mode: mode, observed: func() bool {
					var n int
					if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_observations WHERE claim_id=?`, claim).Scan(&n); err != nil {
						return false
					}
					return n > attempt
				}}
				err := s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 3, *fence)
				if err == nil {
					t.Fatalf("attempt %d accepted ambiguous canonical evidence", attempt)
				}
				if !rpc.injected {
					t.Fatalf("attempt %d did not exercise fault", attempt)
				}
				assertPendingWithoutProof320(t, s, claim)
				var interimProofs int
				if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&interimProofs); err != nil {
					t.Fatalf("attempt %d: count confirmation proofs: %v", attempt, err)
				}
				if interimProofs != 0 {
					t.Fatalf("attempt %d: ambiguous evidence persisted %d confirmation proofs", attempt, interimProofs)
				}
				// Each retry records exactly one diagnostic observation.
				// A failed canonical recheck must never create a proof.
				var attemptObservations int
				if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_observations WHERE claim_id=?`, claim).Scan(&attemptObservations); err != nil {
					t.Fatalf("attempt %d: count observations: %v", attempt, err)
				}
				if attemptObservations != attempt+1 {
					t.Fatalf("attempt %d: expected %d diagnostic observations, got %d", attempt, attempt+1, attemptObservations)
				}
				if base.sends != 0 {
					t.Fatalf("attempt %d broadcast a duplicate payout", attempt)
				}
			}
			var observations int
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_observations WHERE claim_id=?`, claim).Scan(&observations); err != nil || observations != 3 {
				t.Fatalf("expected three durable observations after three ambiguous inspections, got %d: %v", observations, err)
			}
			if err := s.InspectRecordAndResolveConfirmedFenced(ctx, base, claim, 3, *fence); err != nil {
				t.Fatalf("stable evidence rejected: %v", err)
			}
			var proofs int
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil || proofs != 1 {
				t.Fatalf("expected one proof: %d: %v", proofs, err)
			}
			if base.sends != 0 {
				t.Fatal("stable recovery rebroadcast payout")
			}
			// The same already-resolved attempt must not produce a second proof
			// even when an operator repeats the request with a valid fence.
			if err := s.InspectRecordAndResolveConfirmedFenced(ctx, base, claim, 3, *fence); err == nil {
				t.Fatal("already resolved signed attempt was accepted again")
			}
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil || proofs != 1 {
				t.Fatalf("repeated recovery changed proof count: %d: %v", proofs, err)
			}
			if base.sends != 0 {
				t.Fatal("repeated recovery rebroadcast payout")
			}
		})
	}
}
