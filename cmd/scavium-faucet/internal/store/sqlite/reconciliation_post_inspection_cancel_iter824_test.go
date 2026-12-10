package sqlite

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/core/types"
)

// The third canonical-header request is the first additional header lookup
// after InspectSignedAttempt has completed its two canonical-header reads.
// A canceled provider may return a generic error at precisely this boundary.
type canceledPostInspectionHeader824 struct {
	*reconciliationRPC86
	cancel      context.CancelFunc
	headerCalls int
}

func (r *canceledPostInspectionHeader824) HeaderByNumber(ctx context.Context, n *big.Int) (header6565 *types.Header, err6565 error) {
	defer rememberCanonicalFixture6565(r, &header6565, &err6565)
	r.headerCalls++
	if r.headerCalls == 3 {
		r.cancel()
		return nil, errors.New("upstream returned transport error after cancellation")
	}
	return r.reconciliationRPC86.HeaderByNumber(ctx, n)
}

func TestFencedRecovery824CancellationAtPostInspectionHeader(t *testing.T) {
	s, claim, base := recoveryFixture817(t)
	defer s.Close()
	fence, err := s.AcquireReconciliationFence(context.Background(), "post-inspection-824", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	rpc := &canceledPostInspectionHeader824{reconciliationRPC86: base, cancel: cancel}
	err = s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 3, *fence)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation masked: %v", err)
	}
	if rpc.headerCalls != 3 {
		t.Fatalf("wrong fault boundary: %d header calls", rpc.headerCalls)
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
}
