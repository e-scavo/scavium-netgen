package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// The crashed process observed a canonical receipt on the old branch. A new
// process must reject the orphaned receipt, then require new canonical evidence.
func TestFence1075CrashObservationThenReorgSuccessor(t *testing.T) {
	old, id := setupSendingRPC235(t)
	ctx := context.Background()
	var path string
	if err := old.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	old.Close()
	runFence1074Crash(t, path, id)
	next, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer next.Close()
	if _, err := next.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	token, err := next.AcquireReconciliationFence(ctx, "reorg-successor-1075", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	var hash string
	if err := next.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	original := &types.Header{Number: big.NewInt(100)}
	replacement := &types.Header{Number: big.NewInt(100), Extra: []byte("post-crash-reorg-1075")}
	if original.Hash() == replacement.Hash() {
		t.Fatal("reorg fixture not distinct")
	}
	rpc := &reconciliationRPC86{chainID: 31337, height: 110, header: replacement, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: original.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	if err := next.InspectRecordAndResolveConfirmedFenced(ctx, rpc, id, 3, *token); err == nil {
		t.Fatal("orphaned receipt accepted")
	}
	assertPendingWithoutProof320(t, next, id)
	rpc.receipt = &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: replacement.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}
	if err := next.InspectRecordAndResolveConfirmedFenced(ctx, rpc, id, 3, *token); err != nil {
		t.Fatal(err)
	}
	var proofs int
	if err := next.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, id).Scan(&proofs); err != nil || proofs != 1 {
		t.Fatalf("proofs=%d err=%v", proofs, err)
	}
	var status string
	if err := next.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil || status != "confirmed" {
		t.Fatalf("status=%q err=%v", status, err)
	}
	if rpc.sends != 0 {
		t.Fatal("payment retransmitted")
	}
}
