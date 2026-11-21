package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// The batch success result is conditional on the durable proof and the
// original observation. A corrupted observation must never certify a payout.
func TestBatchProof1358RejectsCorruptedObservationAndAudit(t *testing.T) {
	s, claim := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "batch-proof-1358", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	rpc := &reconciliationRPC86{chainID: 31337, height: 102, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	summary, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpc, 3, *fence, 1)
	if err != nil || summary.Resolved != 1 {
		t.Fatalf("summary=%+v err=%v", summary, err)
	}
	var id int64
	if err := s.db.QueryRowContext(ctx, `SELECT observation_id FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&id); err != nil {
		t.Fatal(err)
	}
	proof := map[string]int64{claim: id}
	check := func(want bool) {
		t.Helper()
		err := s.validateResolvedBatchProofs1354(ctx, *fence, proof)
		if (err == nil) != want {
			t.Fatalf("proof valid=%v want=%v err=%v", err == nil, want, err)
		}
	}
	check(true)
	for _, tc := range []struct {
		name, table, col string
		bad              any
		good             any
	}{
		{"missing receipt", "reconciliation_observations", "receipt_found", 0, 1},
		{"not confirmed", "reconciliation_observations", "confirmed", 0, 1},
		{"reverted", "reconciliation_observations", "reverted", 1, 0},
		{"empty resolved timestamp", "reconciliation_confirmations", "resolved_at", "", nil},
		{"blob resolved timestamp", "reconciliation_confirmations", "resolved_at", []byte("2026-11-20T12:00:00Z"), nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			where := "claim_id=?"
			key := any(claim)
			if tc.table == "reconciliation_observations" {
				where = "id=?"
				key = id
			}
			var original any
			if err := s.db.QueryRowContext(ctx, "SELECT "+tc.col+" FROM "+tc.table+" WHERE "+where, key).Scan(&original); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, "UPDATE "+tc.table+" SET "+tc.col+"=? WHERE "+where, tc.bad, key); err != nil {
				t.Fatal(err)
			}
			if err := s.validateResolvedBatchProofs1354(ctx, *fence, proof); err == nil {
				t.Fatal("accepted corrupted proof")
			}
			if _, err := s.db.ExecContext(ctx, "UPDATE "+tc.table+" SET "+tc.col+"=? WHERE "+where, original, key); err != nil {
				t.Fatal(err)
			}
			check(true)
		})
	}
	if rpc.sends != 0 {
		t.Fatal("unexpected broadcast")
	}
}
