package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// 3378: a recorded canonical observation must not authorize an old operator
// after the SQLite connection is restarted and the reconciliation lease is
// transferred. The successor must perform its own canonical inspection.
func TestRecovery3378RecordedObservationCannotCrossRestartFence(t *testing.T) {
	ctx := context.Background()
	s, id := setupSendingRPC235(t)
	var path, hash string
	if err := s.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	old, err := s.AcquireReconciliationFence(ctx, "old-3378", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	rpc := &reconciliationRPC86{chainID: 31337, height: 105, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	observed, observationID, err := s.inspectAndRecordSendingObservationWithID(ctx, rpc, id, 3, *old)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.ReleaseReconciliationFence(ctx, *old); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	successor, err := reopened.AcquireReconciliationFence(ctx, "successor-3378", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if successor.Generation <= old.Generation {
		t.Fatal("generation did not advance")
	}
	if err := reopened.resolveRecordedConfirmedInspection322(ctx, rpc, id, 3, *old, observed, observationID); err == nil {
		t.Fatal("stale recorded observation confirmed payout")
	}
	assertPendingWithoutProof320(t, reopened, id)
	if err := reopened.InspectRecordAndResolveConfirmedFenced(ctx, rpc, id, 3, *successor); err != nil {
		t.Fatalf("fresh canonical inspection: %v", err)
	}
	var status string
	if err := reopened.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil || status != "confirmed" {
		t.Fatalf("status=%q err=%v", status, err)
	}
	if rpc.sends != 0 {
		t.Fatal("recovery broadcast a second transaction")
	}
}

// 3379: an observation from the previous process cannot be used to approve
// a receipt whose canonical block changed after restart. A fresh canonical
// observation must be obtained before the successor commits the ACK.
func TestRecovery3379ChangedCanonicalBlockAfterRestart(t *testing.T) {
	ctx := context.Background()
	s, id := setupSendingRPC235(t)
	var path, hash string
	if err := s.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	first, err := s.AcquireReconciliationFence(ctx, "first-3379", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	rpc := &reconciliationRPC86{chainID: 31337, height: 105, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	if _, _, err := s.inspectAndRecordSendingObservationWithID(ctx, rpc, id, 3, *first); err != nil {
		t.Fatal(err)
	}
	if err := s.ReleaseReconciliationFence(ctx, *first); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	next, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer next.Close()
	successor, err := next.AcquireReconciliationFence(ctx, "second-3379", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	rpc.receipt.BlockHash = common.HexToHash("0xdeadbeef")
	if err := next.InspectRecordAndResolveConfirmedFenced(ctx, rpc, id, 3, *successor); err == nil {
		t.Fatal("noncanonical block confirmed payout")
	}
	assertPendingWithoutProof320(t, next, id)
	rpc.receipt.BlockHash = header.Hash()
	if err := next.InspectRecordAndResolveConfirmedFenced(ctx, rpc, id, 3, *successor); err != nil {
		t.Fatalf("fresh canonical retry: %v", err)
	}
	if rpc.sends != 0 {
		t.Fatal("recovery broadcast a second transaction")
	}
}
