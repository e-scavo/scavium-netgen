package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// TestRecovery908CanonicalReplayAcrossRestarts verifies that a durable canonical
// resolution is idempotent across multiple process-style SQLite reopenings.
// Re-running startup preflight must neither create a second proof nor broadcast.
func TestRecovery908CanonicalReplayAcrossRestarts(t *testing.T) {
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
	header := &types.Header{Number: big.NewInt(100), Extra: []byte("replay-908")}
	for iteration := 0; iteration < 4; iteration++ {
		store, err := Open(path)
		if err != nil {
			t.Fatal(err)
		}
		rpc := &reconciliationRPC86{chainID: 31337, height: 105, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
		run := store.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{Client: rpc, MinConfirmations: 3, Owner: "replay-908", LeaseTTL: 15 * time.Second, MaxClaims: 1})
		if err := run(ctx); err != nil {
			store.Close()
			t.Fatalf("replay %d: %v", iteration, err)
		}
		if rpc.sends != 0 {
			store.Close()
			t.Fatalf("replay %d rebroadcasts=%d", iteration, rpc.sends)
		}
		var proofs, unresolved int
		if err := store.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil {
			store.Close()
			t.Fatal(err)
		}
		if err := store.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&unresolved); err != nil {
			store.Close()
			t.Fatal(err)
		}
		if proofs != 1 || unresolved != 0 {
			store.Close()
			t.Fatalf("replay %d proofs=%d unresolved=%d", iteration, proofs, unresolved)
		}
		var status string
		if err := store.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil {
			store.Close()
			t.Fatal(err)
		}
		if status != "confirmed" {
			store.Close()
			t.Fatalf("replay %d status=%s", iteration, status)
		}
		if err := store.Close(); err != nil {
			t.Fatal(err)
		}
	}
}

// TestRecovery908FailedReceiptNeverConfirms checks that a canonical but failed
// transaction receipt is not misclassified as a successful payout.
func TestRecovery908FailedReceiptNeverConfirms(t *testing.T) {
	ctx := context.Background()
	seed, claim := setupSendingRPC235(t)
	var hash string
	if err := seed.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100), Extra: []byte("failed-908")}
	rpc := &reconciliationRPC86{chainID: 31337, height: 105, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusFailed, GasUsed: 21000}}
	run := seed.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{Client: rpc, MinConfirmations: 3, Owner: "failed-908", LeaseTTL: time.Second, MaxClaims: 1})
	if err := run(ctx); err == nil {
		t.Fatal("failed transaction receipt accepted as successful payout")
	}
	assertPendingWithoutProof320(t, seed, claim)
	if rpc.sends != 0 {
		t.Fatalf("failed receipt caused rebroadcasts=%d", rpc.sends)
	}
}

// TestRecovery908CanceledPreflightDoesNotMutateJournal checks the cancellation
// boundary before reconciliation begins, including absence of broadcasts.
func TestRecovery908CanceledPreflightDoesNotMutateJournal(t *testing.T) {
	seed, claim := setupSendingRPC235(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	rpc := &reconciliationRPC86{chainID: 31337, height: 105}
	run := seed.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{Client: rpc, MinConfirmations: 3, Owner: "canceled-908", LeaseTTL: time.Second, MaxClaims: 1})
	if err := run(ctx); err == nil {
		t.Fatal("canceled preflight unexpectedly succeeded")
	}
	assertPendingWithoutProof320(t, seed, claim)
	if rpc.sends != 0 {
		t.Fatalf("canceled preflight broadcast %d times", rpc.sends)
	}
}
