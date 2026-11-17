package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// TestRecovery907AdversarialReceiptMatrix checks fail-closed behavior after a
// physical SQLite restart for independently corrupted or contradictory RPC
// evidence. It deliberately never broadcasts and never reuses a prior fixture.
func TestRecovery907AdversarialReceiptMatrix(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func(*reconciliationRPC86, string)
	}{
		{"wrong-chain", func(r *reconciliationRPC86, _ string) { r.chainID = 1 }},
		{"wrong-transaction-hash", func(r *reconciliationRPC86, _ string) { r.receipt.TxHash = common.HexToHash("0x1234") }},
		{"wrong-block-hash", func(r *reconciliationRPC86, _ string) { r.receipt.BlockHash = common.HexToHash("0x5678") }},
		{"receipt-from-future", func(r *reconciliationRPC86, _ string) { r.height = 99 }},
		{"missing-canonical-header", func(r *reconciliationRPC86, _ string) { r.header = nil }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			seed, claim := setupSendingRPC235(t)
			var path, hash string
			if err := seed.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
				t.Fatal(err)
			}
			if err := seed.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
				t.Fatal(err)
			}
			if err := seed.Close(); err != nil {
				t.Fatal(err)
			}
			store, err := Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			header := &types.Header{Number: big.NewInt(100)}
			rpc := &reconciliationRPC86{chainID: 31337, height: 105, header: header,
				receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
			tc.mutate(rpc, hash)
			preflight := store.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{
				Client: rpc, MinConfirmations: 3, Owner: "adversarial-907-" + tc.name, LeaseTTL: time.Second, MaxClaims: 1,
			})
			if err := preflight(ctx); err == nil {
				t.Fatal("unsafe evidence accepted")
			}
			assertPendingWithoutProof320(t, store, claim)
			if rpc.sends != 0 {
				t.Fatalf("unexpected rebroadcasts: %d", rpc.sends)
			}
			var proofs, unresolved int
			if err := store.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil {
				t.Fatal(err)
			}
			if err := store.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&unresolved); err != nil {
				t.Fatal(err)
			}
			if proofs != 0 || unresolved != 1 {
				t.Fatalf("proofs=%d unresolved=%d", proofs, unresolved)
			}
			fence, err := store.AcquireReconciliationFence(ctx, "post-907-"+tc.name, time.Second)
			if err != nil {
				t.Fatalf("leaked reconciliation fence: %v", err)
			}
			if err := store.ReleaseReconciliationFence(ctx, *fence); err != nil {
				t.Fatal(err)
			}
		})
	}
}
