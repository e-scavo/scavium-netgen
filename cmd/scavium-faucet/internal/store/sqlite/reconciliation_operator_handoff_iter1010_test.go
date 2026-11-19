package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"
)

// A canceled operator cannot leave a live reconciliation fence behind.
// Each handoff uses the real renewing reconciliation path, not just the
// standalone fence API; the next operator must be able to inspect safely.
func TestRenewingBatch1010CanceledOperatorsDoNotStrandFence(t *testing.T) {
	s, claim, base := recoveryFixture817(t)
	defer s.Close()
	for i := 0; i < 4; i++ {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := s.ReconcileConfirmedSignedTransactionsRenewing348(ctx, base, 3, "canceled-1010", 3*time.Second, 1)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("round %d: canceled call returned %v", i, err)
		}
		token, err := s.AcquireReconciliationFence(context.Background(), "successor-1010", 3*time.Second)
		if err != nil {
			t.Fatalf("round %d: successor blocked: %v", i, err)
		}
		if err := s.ReleaseReconciliationFence(context.Background(), *token); err != nil {
			t.Fatalf("round %d: release: %v", i, err)
		}
	}
	assertPendingWithoutProof320(t, s, claim)
	if base.sends != 0 {
		t.Fatalf("unexpected rebroadcast: %d", base.sends)
	}
	summary, err := s.ReconcileConfirmedSignedTransactionsRenewing348(context.Background(), base, 3, "final-1010", 3*time.Second, 10)
	if err != nil || summary.Resolved != 1 {
		t.Fatalf("final reconciliation: %+v %v", summary, err)
	}
	if base.sends != 0 {
		t.Fatal("final reconciliation rebroadcast")
	}
}
