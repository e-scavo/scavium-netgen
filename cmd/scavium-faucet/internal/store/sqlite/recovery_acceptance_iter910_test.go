package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// TestRecovery910CrossHandleFenceAndResolution exercises a durable signed
// attempt using independent SQLite handles, including a competing lease.
// A failed preflight under another owner's fence must not touch the journal.
func TestRecovery910CrossHandleFenceAndResolution(t *testing.T) {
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
	holder, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer holder.Close()
	worker, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer worker.Close()
	fence, err := holder.AcquireReconciliationFence(ctx, "holder-910", 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100), Extra: []byte("cross-handle-910")}
	rpc := &reconciliationRPC86{chainID: 31337, height: 105, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	run := worker.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{Client: rpc, MinConfirmations: 3, Owner: "worker-910", LeaseTTL: 15 * time.Second, MaxClaims: 1})
	if err := run(ctx); err == nil {
		t.Fatal("competing worker acquired held reconciliation fence")
	}
	assertPendingWithoutProof320(t, worker, claim)
	if rpc.sends != 0 {
		t.Fatalf("competing worker broadcast %d times", rpc.sends)
	}
	if err := holder.ReleaseReconciliationFence(ctx, *fence); err != nil {
		t.Fatal(err)
	}
	if err := run(ctx); err != nil {
		t.Fatalf("canonical recovery after release: %v", err)
	}
	if rpc.sends != 0 {
		t.Fatalf("canonical recovery broadcast %d times", rpc.sends)
	}
	if err := run(ctx); err != nil {
		t.Fatalf("idempotent preflight: %v", err)
	}
	var proofs, unresolved int
	if err := worker.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil {
		t.Fatal(err)
	}
	if err := worker.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&unresolved); err != nil {
		t.Fatal(err)
	}
	if proofs != 1 || unresolved != 0 {
		t.Fatalf("proofs=%d unresolved=%d", proofs, unresolved)
	}
}

// TestRecovery910InvalidConfirmationThresholdFailsClosed checks operator
// configuration validation before any canonical RPC evidence is consumed.
func TestRecovery910InvalidConfirmationThresholdFailsClosed(t *testing.T) {
	for _, threshold := range []uint64{0, ^uint64(0)} {
		t.Run(big.NewInt(0).SetUint64(threshold).String(), func(t *testing.T) {
			ctx := context.Background()
			store, claim := setupSendingRPC235(t)
			defer store.Close()
			rpc := &reconciliationRPC86{chainID: 31337, height: 105}
			run := store.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{Client: rpc, MinConfirmations: threshold, Owner: "invalid-910", LeaseTTL: time.Second, MaxClaims: 1})
			if err := run(ctx); err == nil {
				t.Fatal("invalid confirmation threshold accepted")
			}
			assertPendingWithoutProof320(t, store, claim)
			if rpc.sends != 0 {
				t.Fatalf("broadcasts=%d", rpc.sends)
			}
			fence, err := store.AcquireReconciliationFence(ctx, "after-invalid-910", time.Second)
			if err != nil {
				t.Fatalf("invalid preflight leaked fence: %v", err)
			}
			if err := store.ReleaseReconciliationFence(ctx, *fence); err != nil {
				t.Fatal(err)
			}
		})
	}
}
