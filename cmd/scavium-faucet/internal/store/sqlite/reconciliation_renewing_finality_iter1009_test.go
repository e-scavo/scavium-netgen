package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"
)

// An actively renewed fence does not weaken canonical finality. A provider
// whose head regresses during the second inspection must not confirm a payout.
// A subsequent, independent operator pass can confirm only after stable proof.
func TestRenewingBatch1009RejectsRegressingFinalityAndAllowsStableRetry(t *testing.T) {
	s, claim, base := recoveryFixture817(t)
	defer s.Close()
	ctx := context.Background()
	unstable := &regressingHeadRPC817{reconciliationRPC86: base, matureHead: 110, regressedHead: 100}
	summary, err := s.ReconcileConfirmedSignedTransactionsRenewing348(ctx, unstable, 3, "regression-1009", 3*time.Second, 10)
	if err == nil {
		t.Fatalf("regressing finality accepted: %+v", summary)
	}
	if summary.Resolved != 0 {
		t.Fatalf("regressing finality resolved claim: %+v", summary)
	}
	if unstable.receiptReads <= 4 {
		t.Fatalf("second canonical read missing: %d", unstable.receiptReads)
	}
	assertPendingWithoutProof320(t, s, claim)
	if base.sends != 0 {
		t.Fatal("unexpected rebroadcast")
	}
	stable, err := s.ReconcileConfirmedSignedTransactionsRenewing348(ctx, base, 3, "stable-1009", 3*time.Second, 10)
	if err != nil {
		t.Fatalf("stable retry failed after fence release: %v", err)
	}
	if stable.Resolved != 1 {
		t.Fatalf("stable retry summary: %+v", stable)
	}
	var proofs int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil || proofs != 1 {
		t.Fatalf("proofs=%d err=%v", proofs, err)
	}
	if base.sends != 0 {
		t.Fatal("stable retry rebroadcast")
	}
}

// An expired operator context must not be allowed to acquire a recovery fence.
func TestRenewingBatch1009CanceledBeforeAcquire(t *testing.T) {
	s, _, base := recoveryFixture817(t)
	defer s.Close()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := s.ReconcileConfirmedSignedTransactionsRenewing348(ctx, base, 3, "canceled-1009", 3*time.Second, 10)
	if err == nil || !strings.Contains(err.Error(), "context canceled") {
		t.Fatalf("canceled operation accepted: %v", err)
	}
	token, err := s.AcquireReconciliationFence(context.Background(), "successor-1009", time.Second)
	if err != nil {
		t.Fatalf("canceled operator retained fence: %v", err)
	}
	if err := s.ReleaseReconciliationFence(context.Background(), *token); err != nil {
		t.Fatal(err)
	}
}
