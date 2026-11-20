package sqlite

import (
	"context"
	"math/big"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// A failed journal write must not poison the valid lease or leave a partial
// terminal record; a separate connection can retry with the same live fence.
func TestFence1084FailedResolutionThenOtherHandleRetry(t *testing.T) {
	first, id := setupSendingRPC235(t)
	ctx := context.Background()
	var path, hash string
	if err := first.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	if err := first.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	token, err := first.AcquireReconciliationFence(ctx, "same-fence-retry-1084", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	header := &types.Header{Number: big.NewInt(100)}
	makeRPC := func() *reconciliationRPC86 {
		return &reconciliationRPC86{chainID: 31337, height: 110, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	}
	if _, err = first.db.ExecContext(ctx, `CREATE TRIGGER fault1084 BEFORE UPDATE OF resolved_at ON signed_transaction_attempts BEGIN SELECT RAISE(ABORT,'fault1084'); END`); err != nil {
		t.Fatal(err)
	}
	rpc := makeRPC()
	if err = first.InspectRecordAndResolveConfirmedFenced(ctx, rpc, id, 3, *token); err == nil || !strings.Contains(err.Error(), "fault1084") {
		t.Fatalf("expected journal failure: %v", err)
	}
	assertPendingWithoutProof320(t, second, id)
	var n int
	if err = second.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id=?`, id).Scan(&n); err != nil || n != 0 {
		t.Fatalf("partial transaction %d %v", n, err)
	}
	if err = second.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NOT NULL`, id).Scan(&n); err != nil || n != 0 {
		t.Fatalf("partial journal %d %v", n, err)
	}
	if _, err = second.db.ExecContext(ctx, `DROP TRIGGER fault1084`); err != nil {
		t.Fatal(err)
	}
	rpc = makeRPC()
	if err = second.InspectRecordAndResolveConfirmedFenced(ctx, rpc, id, 3, *token); err != nil {
		t.Fatal(err)
	}
	if rpc.sends != 0 {
		t.Fatal("retransmitted payout")
	}
	assertSingleConfirmation1076(t, first, id)
	if err = first.InspectRecordAndResolveConfirmedFenced(ctx, makeRPC(), id, 3, *token); err == nil {
		t.Fatal("duplicate resolution accepted")
	}
	assertSingleConfirmation1076(t, second, id)
}
