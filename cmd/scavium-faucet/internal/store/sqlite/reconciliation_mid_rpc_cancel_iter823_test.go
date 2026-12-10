package sqlite

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/core/types"
)

// A provider can return an unrelated error after a caller has canceled an
// in-flight head/header read. Cancellation must remain the causal error and
// must not create durable recovery observations or authorize a payout.
type canceledCanonicalRPC823 struct {
	*reconciliationRPC86
	cancel context.CancelFunc
	stage  string
	calls  int
}

func (r *canceledCanonicalRPC823) BlockNumber(ctx context.Context) (uint64, error) {
	if r.stage == "head" && r.calls == 0 {
		r.calls++
		r.cancel()
		return 0, errors.New("upstream head unavailable")
	}
	return r.reconciliationRPC86.BlockNumber(ctx)
}
func (r *canceledCanonicalRPC823) HeaderByNumber(ctx context.Context, n *big.Int) (header6565 *types.Header, err6565 error) {
	defer rememberCanonicalFixture6565(r, &header6565, &err6565)
	if r.stage == "header" && r.calls == 0 {
		r.calls++
		r.cancel()
		return nil, errors.New("upstream canonical header unavailable")
	}
	return r.reconciliationRPC86.HeaderByNumber(ctx, n)
}
func TestFencedRecovery823PreservesMidRPCHeadAndHeaderCancellation(t *testing.T) {
	for _, stage := range []string{"head", "header"} {
		t.Run(stage, func(t *testing.T) {
			s, claim, base := recoveryFixture817(t)
			defer s.Close()
			fence, err := s.AcquireReconciliationFence(context.Background(), "mid-rpc-823-"+stage, time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			rpc := &canceledCanonicalRPC823{reconciliationRPC86: base, cancel: cancel, stage: stage}
			err = s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 3, *fence)
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("cancellation masked at %s: %v", stage, err)
			}
			if rpc.calls != 1 {
				t.Fatalf("fault not reached: %d", rpc.calls)
			}
			assertPendingWithoutProof320(t, s, claim)
			var observations int
			if err := s.db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM reconciliation_observations WHERE claim_id=?`, claim).Scan(&observations); err != nil || observations != 0 {
				t.Fatalf("observations=%d err=%v", observations, err)
			}
			if base.sends != 0 {
				t.Fatal("recovery rebroadcast payout")
			}
			if err := s.InspectRecordAndResolveConfirmedFenced(context.Background(), base, claim, 3, *fence); err != nil {
				t.Fatalf("stable retry: %v", err)
			}
			var proofs int
			if err := s.db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil || proofs != 1 {
				t.Fatalf("proofs=%d err=%v", proofs, err)
			}
			if base.sends != 0 {
				t.Fatal("retry rebroadcast payout")
			}
		})
	}
}
