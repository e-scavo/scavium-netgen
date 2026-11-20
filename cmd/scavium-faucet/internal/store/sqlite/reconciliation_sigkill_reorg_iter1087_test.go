package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Iter1087 combines a real SIGKILL of an uncommitted writer with a chain
// reorganization after lease takeover. A receipt from the orphaned block
// must not be promoted by the successor.
func TestFence1087SIGKILLThenCanonicalReorg(t *testing.T) {
	path, id := setupKilledWriter1085(t)
	next, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer next.Close()
	ctx := context.Background()
	assertPendingWithoutProof320(t, next, id)
	if _, err = next.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	token, err := next.AcquireReconciliationFence(ctx, "reorg-successor-1087", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	var hash string
	if err = next.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	old := &types.Header{Number: big.NewInt(100)}
	replacement := &types.Header{Number: big.NewInt(100), Extra: []byte("sigkill-reorg-1087")}
	rpc := &reconciliationRPC86{chainID: 31337, height: 110, header: replacement, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: old.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	if err = next.InspectRecordAndResolveConfirmedFenced(ctx, rpc, id, 3, *token); err == nil {
		t.Fatal("orphaned receipt accepted after SIGKILL")
	}
	assertPendingWithoutProof320(t, next, id)
	var resolved, txCount int
	if err = next.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NOT NULL`, id).Scan(&resolved); err != nil || resolved != 0 {
		t.Fatalf("resolved=%d err=%v", resolved, err)
	}
	if err = next.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id=?`, id).Scan(&txCount); err != nil || txCount != 0 {
		t.Fatalf("transactions=%d err=%v", txCount, err)
	}
	rpc.receipt.BlockHash = replacement.Hash()
	if err = next.InspectRecordAndResolveConfirmedFenced(ctx, rpc, id, 3, *token); err != nil {
		t.Fatal(err)
	}
	assertSingleConfirmation1076(t, next, id)
	if rpc.sends != 0 {
		t.Fatal("retransmitted signed payment")
	}
}
