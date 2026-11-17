package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// A provider may return the same canonical receipt while reporting a lower
// chain head on the second read. Receipt identity alone is not sufficient:
// the configured confirmation threshold must hold at both inspections.
type regressingHeadRPC817 struct {
	*reconciliationRPC86
	headReads     int
	receiptReads  int
	matureHead    uint64
	regressedHead uint64
}

func (r *regressingHeadRPC817) BlockNumber(ctx context.Context) (uint64, error) {
	r.headReads++
	if r.receiptReads > 4 {
		return r.regressedHead, nil
	}
	return r.matureHead, nil
}

func (r *regressingHeadRPC817) TransactionReceipt(ctx context.Context, hash common.Hash) (*types.Receipt, error) {
	r.receiptReads++
	return r.reconciliationRPC86.TransactionReceipt(ctx, hash)
}

func recoveryFixture817(t *testing.T) (*Store, string, *reconciliationRPC86) {
	t.Helper()
	s, claim := setupSendingRPC235(t)
	var hash string
	if err := s.db.QueryRowContext(context.Background(), `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
		s.Close()
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	rpc := &reconciliationRPC86{chainID: 31337, height: 110, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	return s, claim, rpc
}

func TestFencedRecovery817RejectsFinalityRegressionBetweenReads(t *testing.T) {
	s, claim, base := recoveryFixture817(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "finality-regression-817", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	rpc := &regressingHeadRPC817{reconciliationRPC86: base, matureHead: 110, regressedHead: 100}
	if err := s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 3, *fence); err == nil {
		t.Fatal("finality regression authorized confirmation")
	}
	if rpc.receiptReads <= 4 {
		t.Fatalf("expected a second canonical inspection, receipt reads=%d", rpc.receiptReads)
	}
	assertPendingWithoutProof320(t, s, claim)
	if base.sends != 0 {
		t.Fatal("recovery broadcast payout")
	}
	// Once the provider consistently reports adequate finality, a fresh
	// observation may authorize exactly one durable confirmation.
	base.height = 110
	if err := s.InspectRecordAndResolveConfirmedFenced(ctx, base, claim, 3, *fence); err != nil {
		t.Fatalf("stable finality rejected: %v", err)
	}
	var proofs int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil || proofs != 1 {
		t.Fatalf("proofs=%d err=%v", proofs, err)
	}
	if base.sends != 0 {
		t.Fatal("recovery rebroadcast payout")
	}
}

func TestFencedRecovery817BatchRejectsFinalityRegression(t *testing.T) {
	s, claim, base := recoveryFixture817(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "batch-finality-817", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	rpc := &regressingHeadRPC817{reconciliationRPC86: base, matureHead: 110, regressedHead: 100}
	summary, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpc, 3, *fence, 10)
	if err == nil {
		t.Fatalf("batch accepted finality regression: %+v", summary)
	}
	if summary.Resolved != 0 {
		t.Fatalf("batch falsely resolved: %+v", summary)
	}
	if rpc.receiptReads <= 4 {
		t.Fatalf("expected repeated canonical inspection, receipt reads=%d", rpc.receiptReads)
	}
	assertPendingWithoutProof320(t, s, claim)
	if base.sends != 0 {
		t.Fatal("batch rebroadcast payout")
	}
}
