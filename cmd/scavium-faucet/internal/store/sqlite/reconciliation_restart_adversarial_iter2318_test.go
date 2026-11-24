package sqlite

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/core/types"
)

// Iter2318-2322: exercise distinct RPC failure and contradictory receipt
// classes after a durable restart. No case permits a payout broadcast, a
// partially resolved journal, or a proof written before canonical recovery.
func TestRecovery2318To2322RestartAdversarialRPC(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*reconciliationRPC86)
	}{
		{"2318-transport-failure", func(r *reconciliationRPC86) { r.receiptErr = errors.New("temporary rpc transport failure") }},
		{"2319-wrong-chain-id", func(r *reconciliationRPC86) { r.chainID = 31338 }},
		{"2320-reverted-receipt", func(r *reconciliationRPC86) { r.receipt.Status = types.ReceiptStatusFailed }},
		{"2321-receipt-hash-mismatch", func(r *reconciliationRPC86) { r.receipt.TxHash[0] ^= 0xff }},
		{"2322-receipt-block-number-mismatch", func(r *reconciliationRPC86) { r.receipt.BlockNumber = big.NewInt(99) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			seed, claim := setupSendingRPC235(t)
			ctx := context.Background()
			var path string
			if err := seed.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
				t.Fatal(err)
			}
			if err := seed.Close(); err != nil {
				t.Fatal(err)
			}
			s, err := Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			fence, err := s.AcquireReconciliationFence(ctx, "adversarial-rpc-2318", time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			bad, err := recovery815RPC(s, claim)
			if err != nil {
				t.Fatal(err)
			}
			tc.mutate(bad)
			if err := s.InspectRecordAndResolveConfirmedFenced(ctx, bad, claim, 3, *fence); err == nil {
				t.Fatal("invalid RPC evidence authorized payout")
			}
			assertPendingWithoutProof320(t, s, claim)
			if bad.sends != 0 {
				t.Fatalf("unexpected RPC broadcast: %d", bad.sends)
			}
			good, err := recovery815RPC(s, claim)
			if err != nil {
				t.Fatal(err)
			}
			if err := s.InspectRecordAndResolveConfirmedFenced(ctx, good, claim, 3, *fence); err != nil {
				t.Fatalf("canonical recovery after rejected RPC: %v", err)
			}
			if good.sends != 0 {
				t.Fatal("recovery rebroadcast transaction")
			}
			var proofs, txs, pending int
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil {
				t.Fatal(err)
			}
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id=?`, claim).Scan(&txs); err != nil {
				t.Fatal(err)
			}
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&pending); err != nil {
				t.Fatal(err)
			}
			if proofs != 1 || txs != 1 || pending != 0 {
				t.Fatalf("bad durable resolution: proofs=%d transactions=%d pending=%d", proofs, txs, pending)
			}
		})
	}
}
