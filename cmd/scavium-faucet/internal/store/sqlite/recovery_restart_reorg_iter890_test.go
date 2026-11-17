package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// A durable successful observation is diagnostic evidence, not an authorization
// to confirm after a physical restart. A reorg between observation and commit
// must be rejected even when the replacement block has identical height.
func TestRecovery890ReorgBetweenDurableObservationAndPhysicalRestart(t *testing.T) {
	ctx := context.Background()
	first, claim := setupSendingRPC235(t)
	var path, hash string
	if err := first.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	if err := first.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	token, err := first.AcquireReconciliationFence(ctx, "pre-crash-890", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	original := &types.Header{Number: big.NewInt(100)}
	replacement := &types.Header{Number: big.NewInt(100), Extra: []byte("replacement-after-crash-890")}
	rpc := &reconciliationRPC86{chainID: 31337, height: 110, header: original, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: original.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	observation, observationID, err := first.inspectAndRecordSendingObservationWithID(ctx, rpc, claim, 3, *token)
	if err != nil {
		t.Fatal(err)
	}
	if !observation.Chain.Confirmed {
		t.Fatal("expected durable canonical observation")
	}
	// Model the process crash: its SQLite handle closes without consuming the
	// persisted observation. Expire the lease so a fresh process can recover.
	if _, err := first.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	next, err := second.AcquireReconciliationFence(ctx, "post-crash-890", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	defer second.ReleaseReconciliationFence(context.Background(), *next)
	rpc.header = replacement // same height, different canonical hash
	if err := second.resolveRecordedConfirmedInspection322(ctx, rpc, claim, 3, *next, observation, observationID); err == nil {
		t.Fatal("pre-crash observation authorized a post-reorg confirmation")
	}
	assertPendingWithoutProof320(t, second, claim)
	// A newly recorded receipt from the orphaned block must also fail
	// canonicality under the new process and current fence.
	if err := second.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 3, *next); err == nil {
		t.Fatal("orphaned receipt accepted after restart")
	}
	assertPendingWithoutProof320(t, second, claim)
	if rpc.sends != 0 {
		t.Fatal("reorg recovery broadcast a payout")
	}
	// A fresh canonical receipt for the original signed transaction can now
	// be recorded and resolved, but the stale observation cannot be reused.
	rpc.receipt = &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: replacement.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}
	if err := second.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 3, *next); err != nil {
		t.Fatalf("fresh canonical receipt rejected: %v", err)
	}
	var proofs int
	if err := second.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil || proofs != 1 {
		t.Fatalf("confirmation proofs=%d err=%v", proofs, err)
	}
	if err := second.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 3, *next); err == nil {
		t.Fatal("duplicate confirmation accepted")
	}
	if rpc.sends != 0 {
		t.Fatal("recovery rebroadcast a payout")
	}
}

// The persisted observation cannot be consumed by a different fence owner
// after restart, even when the canonical receipt itself has not changed.
func TestRecovery890PreCrashObservationCannotCrossFenceGeneration(t *testing.T) {
	ctx := context.Background()
	first, claim := setupSendingRPC235(t)
	var path, hash string
	if err := first.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	if err := first.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	old, err := first.AcquireReconciliationFence(ctx, "old-generation-890", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	rpc := &reconciliationRPC86{chainID: 31337, height: 110, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	observed, oid, err := first.inspectAndRecordSendingObservationWithID(ctx, rpc, claim, 3, *old)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := first.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	newer, err := second.AcquireReconciliationFence(ctx, "new-generation-890", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	defer second.ReleaseReconciliationFence(context.Background(), *newer)
	if err := second.resolveRecordedConfirmedInspection322(ctx, rpc, claim, 3, *newer, observed, oid); err == nil {
		t.Fatal("old generation observation accepted by new fence")
	}
	assertPendingWithoutProof320(t, second, claim)
	if rpc.sends != 0 {
		t.Fatal("fence transition broadcast a payout")
	}
}
