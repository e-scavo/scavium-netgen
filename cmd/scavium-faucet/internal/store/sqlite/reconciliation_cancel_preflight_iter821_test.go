package sqlite

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"
)

// The RPC provider may ignore a canceled context and return a misleading
// chain ID. The inspection must preserve the cancellation, not misdiagnose
// the provider identity or persist an observation.
type cancelFirstChainIDRPC821 struct {
	*reconciliationRPC86
	cancel context.CancelFunc
	calls  int
	rpcErr error
}

func (r *cancelFirstChainIDRPC821) ChainID(ctx context.Context) (*big.Int, error) {
	r.calls++
	r.cancel()
	if r.rpcErr != nil {
		return nil, r.rpcErr
	}
	return big.NewInt(1), nil
}

func TestFencedRecovery821PreservesCancellationDuringFirstChainID(t *testing.T) {
	for _, tc := range []struct {
		name   string
		rpcErr error
	}{
		{name: "misleading-chain-id"},
		{name: "unrelated-rpc-error", rpcErr: errors.New("provider failed")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, claim, base := recoveryFixture817(t)
			defer s.Close()
			fence, err := s.AcquireReconciliationFence(context.Background(), "cancel-first-chain-821", time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			rpc := &cancelFirstChainIDRPC821{reconciliationRPC86: base, cancel: cancel, rpcErr: tc.rpcErr}
			err = s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 3, *fence)
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("expected context cancellation, got %v", err)
			}
			if rpc.calls != 1 {
				t.Fatalf("unexpected chain ID calls: %d", rpc.calls)
			}
			assertPendingWithoutProof320(t, s, claim)
			var observations int
			if err := s.db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM reconciliation_observations WHERE claim_id=?`, claim).Scan(&observations); err != nil || observations != 0 {
				t.Fatalf("unexpected persisted observations: count=%d err=%v", observations, err)
			}
			if base.sends != 0 {
				t.Fatal("recovery broadcast payout")
			}
			if err := s.InspectRecordAndResolveConfirmedFenced(context.Background(), base, claim, 3, *fence); err != nil {
				t.Fatalf("stable retry rejected: %v", err)
			}
			var proofs int
			if err := s.db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil || proofs != 1 {
				t.Fatalf("proofs=%d err=%v", proofs, err)
			}
		})
	}
}
