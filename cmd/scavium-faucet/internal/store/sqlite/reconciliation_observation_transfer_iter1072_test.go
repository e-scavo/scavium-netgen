package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// A durable canonical observation made by the old lease owner must not be
// committed after another process takes ownership. The successor must obtain
// and persist fresh evidence before resolving the payment.
func TestFence1072ObservationTransferRequiresFreshSuccessorEvidence(t *testing.T) {
	old, id := setupSendingRPC235(t)
	ctx := context.Background()
	var path string
	if err := old.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	defer old.Close()
	next, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer next.Close()
	token, err := old.AcquireReconciliationFence(ctx, "observer-1072", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	var hash string
	if err := old.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	rpc := &reconciliationRPC86{chainID: 31337, height: 110, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	observed, observationID, err := old.inspectAndRecordSendingObservationWithID(ctx, rpc, id, 3, *token)
	if err != nil {
		t.Fatal(err)
	}
	if !observed.Chain.Confirmed {
		t.Fatal("expected confirmed canonical observation")
	}
	if _, err := next.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	successor, err := next.AcquireReconciliationFence(ctx, "successor-1072", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if successor.Generation != token.Generation+1 {
		t.Fatal("generation not advanced")
	}
	if err := old.resolveRecordedConfirmedInspection322(ctx, rpc, id, 3, *token, observed, observationID); err == nil {
		t.Fatal("stale observer resolved confirmed payment")
	}
	assertPendingWithoutProof320(t, next, id)
	if rpc.sends != 0 {
		t.Fatal("recovery broadcast payment")
	}
	if err := next.InspectRecordAndResolveConfirmedFenced(ctx, rpc, id, 3, *successor); err != nil {
		t.Fatal(err)
	}
	var status string
	if err := next.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil || status != "confirmed" {
		t.Fatalf("status=%q err=%v", status, err)
	}
	var proofs int
	if err := next.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, id).Scan(&proofs); err != nil || proofs != 1 {
		t.Fatalf("proofs=%d err=%v", proofs, err)
	}
	if err := old.resolveRecordedConfirmedInspection322(ctx, rpc, id, 3, *token, observed, observationID); err == nil {
		t.Fatal("stale owner resolved twice")
	}
	if rpc.sends != 0 {
		t.Fatal("successor rebroadcast payment")
	}
}
