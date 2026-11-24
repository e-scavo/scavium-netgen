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

// Iter2395-2398: a succession of independent process-like SQLite opens must
// never convert RPC errors, reorg evidence or a failed receipt into a payout.
// The final canonical receipt is evaluated afresh, under a new fence.
func TestRecovery2395To2398AdversarialReopens(t *testing.T) {
	ctx := context.Background()
	s, claim := setupSendingRPC235(t)
	var path, hash string
	if err := s.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	canonical := &types.Header{Number: big.NewInt(100)}
	receipt := func() *types.Receipt {
		return &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: canonical.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}
	}
	stages := []struct {
		name         string
		rpc          *reconciliationRPC86
		wantResolved int
		wantError    bool
	}{
		{"2395-rpc-failure", &reconciliationRPC86{chainID: 31337, height: 110, receiptErr: errors.New("temporary RPC failure")}, 0, true},
		{"2396-reorganized-header", &reconciliationRPC86{chainID: 31337, height: 110, header: &types.Header{Number: big.NewInt(100), Extra: []byte("orphan")}, receipt: receipt()}, 0, true},
		{"2397-reverted-receipt", &reconciliationRPC86{chainID: 31337, height: 110, header: canonical, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: canonical.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusFailed, GasUsed: 21000}}, 0, false},
		{"2398-canonical-recovery", &reconciliationRPC86{chainID: 31337, height: 110, header: canonical, receipt: receipt()}, 1, false},
	}
	for _, stage := range stages {
		t.Run(stage.name, func(t *testing.T) {
			reopened, err := Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer reopened.Close()
			fence, err := reopened.AcquireReconciliationFence(ctx, stage.name, 20*time.Second)
			if err != nil {
				t.Fatal(err)
			}
			result, err := reopened.ReconcileConfirmedSignedTransactionsFenced(ctx, stage.rpc, 3, *fence, 1)
			if stage.wantError && err == nil {
				t.Fatalf("invalid evidence accepted: %+v", result)
			}
			if !stage.wantError && (err != nil || result.Resolved != stage.wantResolved) {
				t.Fatalf("canonical evidence rejected: %+v %v", result, err)
			}
			if stage.rpc.sends != 0 {
				t.Fatalf("unexpected rebroadcast: %d", stage.rpc.sends)
			}
			var status string
			var unresolved, confirmations int
			if err := reopened.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil {
				t.Fatal(err)
			}
			if err := reopened.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&unresolved); err != nil {
				t.Fatal(err)
			}
			if err := reopened.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&confirmations); err != nil {
				t.Fatal(err)
			}
			if stage.wantResolved == 0 && (status != "sending" || unresolved != 1 || confirmations != 0) {
				t.Fatalf("invalid evidence mutated state: %s %d %d", status, unresolved, confirmations)
			}
			if stage.wantResolved == 1 && (status != "confirmed" || unresolved != 0 || confirmations != 1) {
				t.Fatalf("canonical evidence not durable: %s %d %d", status, unresolved, confirmations)
			}
			if err := reopened.ReleaseReconciliationFence(ctx, *fence); err != nil {
				t.Fatal(err)
			}
		})
	}
}
