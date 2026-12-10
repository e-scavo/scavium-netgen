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

// Faults begin only after the first inspection has been committed. This
// avoids brittle assumptions about the number of RPC calls per inspection.
type secondReadFaultRPC829 struct {
	*reconciliationRPC86
	observed func() bool
	mode     string
	injected bool
}

func (r *secondReadFaultRPC829) TransactionReceipt(ctx context.Context, hash common.Hash) (*types.Receipt, error) {
	if r.observed() {
		r.injected = true
		switch r.mode {
		case "receipt-missing":
			return nil, nil
		case "receipt-rpc-error":
			return nil, errors.New("injected RPC transport failure")
		}
	}
	return r.reconciliationRPC86.TransactionReceipt(ctx, hash)
}

func (r *secondReadFaultRPC829) HeaderByNumber(ctx context.Context, number *big.Int) (header6565 *types.Header, err6565 error) {
	defer rememberCanonicalFixture6565(r, &header6565, &err6565)
	if r.observed() {
		r.injected = true
		switch r.mode {
		case "header-missing":
			return nil, nil
		case "header-rpc-error":
			return nil, errors.New("injected canonical header failure")
		case "header-reorg":
			return &types.Header{Number: big.NewInt(100), Extra: []byte("different canonical block")}, nil
		}
	}
	return r.reconciliationRPC86.HeaderByNumber(ctx, number)
}

func TestFencedRecovery829SecondInspectionRPCFailuresFailClosed(t *testing.T) {
	for _, mode := range []string{"receipt-missing", "receipt-rpc-error", "header-missing", "header-rpc-error", "header-reorg"} {
		t.Run(mode, func(t *testing.T) {
			s, claim, base := recoveryFixture817(t)
			defer s.Close()
			ctx := context.Background()
			fence, err := s.AcquireReconciliationFence(ctx, "fault-829", time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			rpc := &secondReadFaultRPC829{reconciliationRPC86: base, mode: mode, observed: func() bool { return committedObservation818(s.db, claim) }}
			if err := s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 3, *fence); err == nil {
				t.Fatal("ambiguous second RPC inspection authorized confirmation")
			}
			if !rpc.injected {
				t.Fatal("fault did not reach second inspection")
			}
			assertPendingWithoutProof320(t, s, claim)
			var observations int
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_observations WHERE claim_id=?`, claim).Scan(&observations); err != nil || observations != 1 {
				t.Fatalf("expected exactly one durable first observation, got %d: %v", observations, err)
			}
			if base.sends != 0 {
				t.Fatal("uncertain recovery rebroadcast transaction")
			}
			// A later independent attempt may confirm with stable canonical evidence.
			if err := s.InspectRecordAndResolveConfirmedFenced(ctx, base, claim, 3, *fence); err != nil {
				t.Fatalf("stable subsequent inspection rejected: %v", err)
			}
			var proofs int
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil || proofs != 1 {
				t.Fatalf("expected one confirmation proof, got %d: %v", proofs, err)
			}
			if base.sends != 0 {
				t.Fatal("stable recovery rebroadcast transaction")
			}
		})
	}
}

// Batch reconciliation must preserve the same fail-closed behavior as the
// single-claim operator endpoint; a batch error cannot imply a resolved claim.
func TestFencedRecovery829BatchSecondInspectionFaultFailsClosed(t *testing.T) {
	for _, mode := range []string{"receipt-rpc-error", "header-reorg"} {
		t.Run(mode, func(t *testing.T) {
			s, claim, base := recoveryFixture817(t)
			defer s.Close()
			ctx := context.Background()
			fence, err := s.AcquireReconciliationFence(ctx, "batch-fault-829", time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			rpc := &secondReadFaultRPC829{reconciliationRPC86: base, mode: mode, observed: func() bool { return committedObservation818(s.db, claim) }}
			summary, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpc, 3, *fence, 10)
			if err == nil || summary.Resolved != 0 {
				t.Fatalf("batch accepted ambiguous evidence: summary=%+v err=%v", summary, err)
			}
			if !rpc.injected {
				t.Fatal("batch never reached injected second inspection")
			}
			assertPendingWithoutProof320(t, s, claim)
			if base.sends != 0 {
				t.Fatal("batch rebroadcast an uncertain payout")
			}
		})
	}
}
