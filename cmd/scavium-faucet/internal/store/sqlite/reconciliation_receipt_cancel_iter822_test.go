package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// A provider that ignores cancellation may return an unrelated transport
// failure after the caller has canceled. The operator must report cancellation
// without recording an observation or changing the signed payment.
type cancelReceiptRPC822 struct {
	*reconciliationRPC86
	cancel  context.CancelFunc
	calls   int
	failure error
}

func (r *cancelReceiptRPC822) TransactionReceipt(ctx context.Context, hash common.Hash) (*types.Receipt, error) {
	r.calls++
	if r.calls == 1 {
		r.cancel()
		return nil, r.failure
	}
	return r.reconciliationRPC86.TransactionReceipt(ctx, hash)
}
func TestFencedRecovery822ReceiptCancellationPreservesPending(t *testing.T) {
	for _, tc := range []struct {
		name    string
		failure error
	}{
		{"transport-error", errors.New("provider disconnected")},
		{"missing-receipt", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, claim, base := recoveryFixture817(t)
			defer s.Close()
			fence, err := s.AcquireReconciliationFence(context.Background(), "cancel-receipt-822", time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			rpc := &cancelReceiptRPC822{reconciliationRPC86: base, cancel: cancel, failure: tc.failure}
			err = s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 3, *fence)
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("cancellation masked: %v", err)
			}
			if rpc.calls != 1 {
				t.Fatalf("receipt calls=%d", rpc.calls)
			}
			assertPendingWithoutProof320(t, s, claim)
			var observations int
			if err := s.db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM reconciliation_observations WHERE claim_id=?`, claim).Scan(&observations); err != nil || observations != 0 {
				t.Fatalf("observations=%d err=%v", observations, err)
			}
			if base.sends != 0 {
				t.Fatal("recovery rebroadcast signed transaction")
			}
			if err := s.InspectRecordAndResolveConfirmedFenced(context.Background(), base, claim, 3, *fence); err != nil {
				t.Fatalf("stable retry: %v", err)
			}
			var proofs int
			if err := s.db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil || proofs != 1 {
				t.Fatalf("proofs=%d err=%v", proofs, err)
			}
			if base.sends != 0 {
				t.Fatal("retry rebroadcast signed transaction")
			}
		})
	}
}
