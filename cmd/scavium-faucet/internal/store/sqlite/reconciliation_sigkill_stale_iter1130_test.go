package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Iter1130: a durable token captured before a real SIGKILL must never
// authorize the successor's claim, even if a fresh canonical receipt exists.
func TestFence1130SIGKILLStaleTokenCannotResolve(t *testing.T) {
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
	if _, err := next.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	successor, err := next.AcquireReconciliationFence(ctx, "successor-1130", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	var hash string
	if err := next.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	rpc := &reconciliationRPC86{chainID: 31337, height: 110, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	if err := old.InspectRecordAndResolveConfirmedFenced(ctx, rpc, id, 3, stale); err == nil {
		t.Fatal("stale killed-process token resolved a claim")
	}
	assertPendingWithoutProof320(t, next, id)
	var resolved, transactions int
	if err := next.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NOT NULL`, id).Scan(&resolved); err != nil {
		t.Fatal(err)
	}
	if err := next.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id=?`, id).Scan(&transactions); err != nil {
		t.Fatal(err)
	}
	if resolved != 0 || transactions != 0 {
		t.Fatalf("stale token mutated journal: resolved=%d transactions=%d", resolved, transactions)
	}
	resolveAfterKill1085(t, next, id, *successor)
	if rpc.sends != 0 {
		t.Fatal("stale token retransmitted payout")
	}
}
