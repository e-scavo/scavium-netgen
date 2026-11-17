package sqlite

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// The operator's two canonical reads must not silently accept a provider
// whose network identity changes after the first durable observation.
type changingChainIDRPC818 struct {
	*reconciliationRPC86
	reads int
}

func (r *changingChainIDRPC818) ChainID(ctx context.Context) (*big.Int, error) {
	r.reads++
	// A successful first inspection makes five ChainID calls. Drift
	// begins at the first call of the second inspection.
	if r.reads >= 6 {
		return big.NewInt(1), nil
	}
	return r.reconciliationRPC86.ChainID(ctx)
}

func (r *changingChainIDRPC818) TransactionReceipt(ctx context.Context, hash common.Hash) (*types.Receipt, error) {
	return r.reconciliationRPC86.TransactionReceipt(ctx, hash)
}

func TestFencedRecovery818RejectsChainIDDriftAcrossInspections(t *testing.T) {
	s, claim, base := recoveryFixture817(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "chain-drift-818", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	rpc := &changingChainIDRPC818{reconciliationRPC86: base}
	if err := s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 3, *fence); err == nil {
		t.Fatal("changed RPC chain identity authorized confirmation")
	}
	if rpc.reads < 6 {
		t.Fatalf("second inspection was not reached: %d chain-id reads", rpc.reads)
	}
	assertPendingWithoutProof320(t, s, claim)
	var observations int
	if err := s.db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM reconciliation_observations WHERE claim_id=?`, claim).Scan(&observations); err != nil || observations != 1 {
		t.Fatalf("expected one committed first observation, got %d: %v", observations, err)
	}
	if base.sends != 0 {
		t.Fatal("recovery broadcast a payout")
	}
	if err := s.InspectRecordAndResolveConfirmedFenced(ctx, base, claim, 3, *fence); err != nil {
		t.Fatalf("stable chain identity could not recover: %v", err)
	}
	var proofs int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil || proofs != 1 {
		t.Fatalf("proofs=%d err=%v", proofs, err)
	}
}

// A caller may cancel after a valid observation has been written but before
// the second RPC read. Cancellation must prevent the durable confirmation.
type cancelSecondInspectionRPC818 struct {
	*reconciliationRPC86
	cancel context.CancelFunc
	reads  int
}

func (r *cancelSecondInspectionRPC818) ChainID(ctx context.Context) (*big.Int, error) {
	r.reads++
	// Cancel only after the first observation has been committed.
	if r.reads == 6 {
		r.cancel()
	}
	return r.reconciliationRPC86.ChainID(ctx)
}
func (r *cancelSecondInspectionRPC818) TransactionReceipt(ctx context.Context, hash common.Hash) (*types.Receipt, error) {
	// Receipt calls must not advance the ChainID counter: otherwise the
	// cancellation fires during the first inspection, before persistence.
	return r.reconciliationRPC86.TransactionReceipt(ctx, hash)
}
func TestFencedRecovery818CancellationBetweenCanonicalReads(t *testing.T) {
	s, claim, base := recoveryFixture817(t)
	defer s.Close()
	lease, err := s.AcquireReconciliationFence(context.Background(), "cancel-818", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	rpc := &cancelSecondInspectionRPC818{reconciliationRPC86: base, cancel: cancel}
	err = s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 3, *lease)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected canceled recovery, got %v", err)
	}
	if rpc.reads < 6 {
		t.Fatalf("second inspection not reached: %d", rpc.reads)
	}
	assertPendingWithoutProof320(t, s, claim)
	var observations int
	if err := s.db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM reconciliation_observations WHERE claim_id=?`, claim).Scan(&observations); err != nil || observations != 1 {
		t.Fatalf("expected one committed first observation, got %d: %v", observations, err)
	}
	if base.sends != 0 {
		t.Fatal("canceled recovery broadcast")
	}
	if err := s.InspectRecordAndResolveConfirmedFenced(context.Background(), base, claim, 3, *lease); err != nil {
		t.Fatalf("fresh context recovery rejected: %v", err)
	}
	var proofs int
	if err := s.db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil || proofs != 1 {
		t.Fatalf("proofs=%d err=%v", proofs, err)
	}
}

// Regression guard: receipt traffic must not advance the counter used to
// target the second canonical ChainID inspection. Otherwise the fault may
// fire before the first SQLite observation has been committed.
func TestCancellationFaultCounter820CountsOnlyChainID(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	rpc := &cancelSecondInspectionRPC818{
		reconciliationRPC86: &reconciliationRPC86{chainID: 31337},
		cancel:              cancel,
	}
	for i := 0; i < 5; i++ {
		if _, err := rpc.ChainID(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if err := ctx.Err(); err != nil {
		t.Fatalf("canceled before sixth ChainID: %v", err)
	}
	if rpc.reads != 5 {
		t.Fatalf("unexpected chain ID reads: %d", rpc.reads)
	}
	_, _ = rpc.TransactionReceipt(ctx, common.Hash{})
	if rpc.reads != 5 || ctx.Err() != nil {
		t.Fatalf("receipt advanced chain ID counter: reads=%d ctx=%v", rpc.reads, ctx.Err())
	}
	_, _ = rpc.ChainID(ctx)
	if !errors.Is(ctx.Err(), context.Canceled) || rpc.reads != 6 {
		t.Fatalf("expected cancellation on sixth ChainID: reads=%d ctx=%v", rpc.reads, ctx.Err())
	}
}
