package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// A lease successor must not promote an orphaned receipt even if the prior
// process persisted a canonical observation before losing authority.
func TestFence1073TakeoverReorgRejectsOldProofAndAcceptsNewCanonical(t *testing.T) {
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
	token, err := old.AcquireReconciliationFence(ctx, "observer-1073", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	var hash string
	if err := old.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	original := &types.Header{Number: big.NewInt(100)}
	replacement := &types.Header{Number: big.NewInt(100), Extra: []byte("takeover-reorg-1073")}
	rpc := &reconciliationRPC86{chainID: 31337, height: 110, header: original, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: original.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	observed, oid, err := old.inspectAndRecordSendingObservationWithID(ctx, rpc, id, 3, *token)
	if err != nil {
		t.Fatal(err)
	}
	if !observed.Chain.Confirmed {
		t.Fatal("expected initial canonical receipt")
	}
	if _, err := next.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	successor, err := next.AcquireReconciliationFence(ctx, "successor-1073", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	rpc.header = replacement
	if err := old.resolveRecordedConfirmedInspection322(ctx, rpc, id, 3, *token, observed, oid); err == nil {
		t.Fatal("stale owner resolved after takeover and reorg")
	}
	if err := next.InspectRecordAndResolveConfirmedFenced(ctx, rpc, id, 3, *successor); err == nil {
		t.Fatal("successor accepted orphaned receipt")
	}
	assertPendingWithoutProof320(t, next, id)
	rpc.receipt = &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: replacement.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}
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
	if rpc.sends != 0 {
		t.Fatal("recovery broadcast payment")
	}
}
