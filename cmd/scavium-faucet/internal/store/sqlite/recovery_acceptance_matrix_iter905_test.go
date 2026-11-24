package sqlite

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// TestRecovery905RestartedUnknownReorgAndCanonicalResolution exercises a
// single durable signed payout across several independently opened handles.
// An unknown RPC result and an orphaned receipt must never create a second
// broadcast or a confirmation; only the original transaction's canonical
// receipt may resolve the reservation, exactly once.
func TestRecovery905RestartedUnknownReorgAndCanonicalResolution(t *testing.T) {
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

	oldBlock := &types.Header{Number: big.NewInt(100), Extra: []byte("orphan-905")}
	canonical := &types.Header{Number: big.NewInt(100), Extra: []byte("canonical-905")}
	scenarios := []struct {
		name   string
		rpc    *reconciliationRPC86
		accept bool
	}{
		{"receipt-not-found", &reconciliationRPC86{chainID: 31337, height: 105, receiptErr: ethereum.NotFound}, false},
		{"provider-outage", &reconciliationRPC86{chainID: 31337, height: 105, receiptErr: errors.New("rpc unavailable")}, false},
		{"orphaned-receipt", &reconciliationRPC86{chainID: 31337, height: 105, header: canonical, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: oldBlock.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}, false},
		{"canonical-receipt", &reconciliationRPC86{chainID: 31337, height: 105, header: canonical, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: canonical.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}, true},
	}
	for _, scenario := range scenarios {
		t.Run(scenario.name, func(t *testing.T) {
			handle, err := Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer handle.Close()
			// Iter2404: this test exercises canonical recovery, not lease expiry. Under
			// full-suite -race instrumentation and concurrent package execution, the
			// initial inventory and RPC stages may take longer than the former
			// 15-second fixture TTL. Give the test a generous finite lease while
			// retaining production expiry, fencing and renewal checks unchanged.
			run := handle.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{Client: scenario.rpc, MinConfirmations: 3, Owner: "matrix-905-" + scenario.name, LeaseTTL: 90 * time.Second, MaxClaims: 1})
			err = run(ctx)
			if scenario.accept && err != nil {
				t.Fatalf("canonical recovery: %v", err)
			}
			if !scenario.accept && err == nil {
				t.Fatal("uncertain/noncanonical receipt accepted")
			}
			if !scenario.accept {
				assertPendingWithoutProof320(t, handle, claim)
			}
			if scenario.rpc.sends != 0 {
				t.Fatalf("recovery rebroadcast %d times", scenario.rpc.sends)
			}
			var proofs, unresolved int
			if err := handle.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil {
				t.Fatal(err)
			}
			if err := handle.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&unresolved); err != nil {
				t.Fatal(err)
			}
			// A preflight must release its lease even when the RPC result is uncertain.
			lease, leaseErr := handle.AcquireReconciliationFence(ctx, "post-905-"+scenario.name, time.Second)
			if leaseErr != nil {
				t.Fatalf("preflight leaked reconciliation fence: %v", leaseErr)
			}
			if err := handle.ReleaseReconciliationFence(ctx, *lease); err != nil {
				t.Fatal(err)
			}
			if scenario.accept && (proofs != 1 || unresolved != 0) {
				t.Fatalf("canonical proofs=%d unresolved=%d", proofs, unresolved)
			}
			if !scenario.accept && (proofs != 0 || unresolved != 1) {
				t.Fatalf("uncertain proofs=%d unresolved=%d", proofs, unresolved)
			}
		})
	}
	// A further physical restart must preserve the exact one-proof result.
	last, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer last.Close()
	var status string
	if err := last.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil || status != "confirmed" {
		t.Fatalf("final status=%q err=%v", status, err)
	}
	var count int
	if err := last.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&count); err != nil || count != 1 {
		t.Fatalf("final proofs=%d err=%v", count, err)
	}
}
