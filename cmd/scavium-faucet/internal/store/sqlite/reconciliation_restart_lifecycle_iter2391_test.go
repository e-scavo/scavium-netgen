package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Iter2391-2394: a signed transaction is never rebroadcast or released merely
// because the operator restarted between ambiguous and canonical RPC evidence.
// Each stage owns a new SQLite connection and a new reconciliation fence.
func TestRecovery2391To2394RestartedFencedReconciliation(t *testing.T) {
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
	header := &types.Header{Number: big.NewInt(100)}
	scenarios := []struct {
		name                                     string
		rpc                                      *reconciliationRPC86
		wantInspected, wantResolved, wantPending int
	}{
		{"2391-missing-receipt", &reconciliationRPC86{chainID: 31337, height: 110, receiptErr: ethereum.NotFound}, 1, 0, 1},
		{"2392-insufficient-confirmations", &reconciliationRPC86{chainID: 31337, height: 100, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}, 1, 0, 1},
		{"2393-canonical-finality", &reconciliationRPC86{chainID: 31337, height: 110, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}, 1, 1, 0},
		{"2394-idempotent-replay", &reconciliationRPC86{chainID: 31337, height: 110, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}, 0, 0, 0},
	}
	for _, tc := range scenarios {
		t.Run(tc.name, func(t *testing.T) {
			reopened, err := Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer reopened.Close()
			fence, err := reopened.AcquireReconciliationFence(ctx, tc.name, 20*time.Second)
			if err != nil {
				t.Fatal(err)
			}
			result, err := reopened.ReconcileConfirmedSignedTransactionsFenced(ctx, tc.rpc, 3, *fence, 1)
			if err != nil {
				t.Fatal(err)
			}
			if result.Inspected != tc.wantInspected || result.Resolved != tc.wantResolved || result.Unresolved != tc.wantPending {
				t.Fatalf("unexpected summary: %+v", result)
			}
			if tc.rpc.sends != 0 {
				t.Fatalf("unexpected rebroadcast: %d", tc.rpc.sends)
			}
			var status string
			var unresolved, proofs int
			if err := reopened.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil {
				t.Fatal(err)
			}
			if err := reopened.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&unresolved); err != nil {
				t.Fatal(err)
			}
			if err := reopened.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil {
				t.Fatal(err)
			}
			if tc.wantPending == 1 && (status != "sending" || unresolved != 1 || proofs != 0) {
				t.Fatalf("ambiguous evidence mutated journal: status=%s unresolved=%d proofs=%d", status, unresolved, proofs)
			}
			if tc.wantPending == 0 && (status != "confirmed" || unresolved != 0 || proofs != 1) {
				t.Fatalf("finality not durable/idempotent: status=%s unresolved=%d proofs=%d", status, unresolved, proofs)
			}
			if err := reopened.ReleaseReconciliationFence(ctx, *fence); err != nil {
				t.Fatal(err)
			}
		})
	}
}
