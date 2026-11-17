package sqlite

import (
	"context"
	"fmt"
	"testing"
	"time"
)

// A provider may preserve receipt identity while lowering the canonical head
// after the diagnostic observation has been committed. The recovery path must
// refuse finality regression without creating a confirmation or resending.
type observedHeadRegression838 struct {
	*reconciliationRPC86
	observed  func() bool
	injected  bool
	regressed uint64
}

func (r *observedHeadRegression838) BlockNumber(ctx context.Context) (uint64, error) {
	if r.observed() {
		r.injected = true
		return r.regressed, nil
	}
	return r.reconciliationRPC86.BlockNumber(ctx)
}

func TestFencedRecovery838HeadRegressionAfterDurableObservation(t *testing.T) {
	for _, head := range []uint64{99, 100, 101} {
		t.Run(fmt.Sprintf("head-%d", head), func(t *testing.T) {
			s, claim, base := recoveryFixture817(t)
			defer s.Close()
			ctx := context.Background()
			fence, err := s.AcquireReconciliationFence(ctx, "head-regression-838", time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			rpc := &observedHeadRegression838{reconciliationRPC86: base, regressed: head, observed: func() bool { return committedObservation818(s.db, claim) }}
			if err := s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 3, *fence); err == nil {
				t.Fatal("regressed chain head authorized confirmation")
			}
			if !rpc.injected {
				t.Fatal("fault was not injected after durable observation")
			}
			assertPendingWithoutProof320(t, s, claim)
			var observations, confirmations int
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_observations WHERE claim_id=?`, claim).Scan(&observations); err != nil || observations != 1 {
				t.Fatalf("observations=%d err=%v", observations, err)
			}
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&confirmations); err != nil || confirmations != 0 {
				t.Fatalf("confirmations=%d err=%v", confirmations, err)
			}
			if base.sends != 0 {
				t.Fatal("regression caused duplicate broadcast")
			}
			if err := s.InspectRecordAndResolveConfirmedFenced(ctx, base, claim, 3, *fence); err != nil {
				t.Fatalf("stable retry: %v", err)
			}
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&confirmations); err != nil || confirmations != 1 {
				t.Fatalf("stable confirmation count=%d err=%v", confirmations, err)
			}
			if base.sends != 0 {
				t.Fatal("stable retry broadcast payout")
			}
		})
	}
}
