package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Iter1131: takeover after SIGKILL does not allow an old generation to
// record orphaned-chain evidence or supersede the successor's observations.
func TestFence1131SIGKILLStaleGenerationAndReorg(t *testing.T) {
	path, id := setupKilledWriter1085(t)
	old, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer old.Close()
	next, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer next.Close()
	ctx := context.Background()
	var stale ReconciliationFence
	var expiry string
	if err := old.db.QueryRowContext(ctx, `SELECT generation,owner,expires_at FROM reconciliation_fence WHERE id=1`).Scan(&stale.Generation, &stale.Owner, &expiry); err != nil {
		t.Fatal(err)
	}
	stale.ExpiresAt, err = time.Parse(time.RFC3339Nano, expiry)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = next.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	winner, err := next.AcquireReconciliationFence(ctx, "reorg-winner-1131", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	var hash string
	if err = next.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	orphan := &types.Header{Number: big.NewInt(100)}
	canonical := &types.Header{Number: big.NewInt(100), Extra: []byte("successor-1131")}
	rpc := &reconciliationRPC86{chainID: 31337, height: 110, header: canonical, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: orphan.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	if err = old.InspectRecordAndResolveConfirmedFenced(ctx, rpc, id, 3, stale); err == nil {
		t.Fatal("stale owner accepted orphaned receipt")
	}
	if err = next.InspectRecordAndResolveConfirmedFenced(ctx, rpc, id, 3, *winner); err == nil {
		t.Fatal("successor accepted orphaned receipt")
	}
	assertPendingWithoutProof320(t, next, id)
	rpc.receipt.BlockHash = canonical.Hash()
	if err = old.InspectRecordAndResolveConfirmedFenced(ctx, rpc, id, 3, stale); err == nil {
		t.Fatal("stale owner accepted canonical receipt")
	}
	resolveAfterKill1085(t, next, id, *winner)
	if rpc.sends != 0 {
		t.Fatal("retransmission during reorg recovery")
	}
}
