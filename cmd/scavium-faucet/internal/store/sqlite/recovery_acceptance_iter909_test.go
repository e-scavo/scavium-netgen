package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// TestRecovery909FinalityTransitionAcrossRestarts exercises the same signed
// attempt across insufficient finality, canonical resolution, and replay.
// No stage may submit a replacement payout.
func TestRecovery909FinalityTransitionAcrossRestarts(t *testing.T) {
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
	header := &types.Header{Number: big.NewInt(100), Extra: []byte("finality-transition-909")}
	for _, step := range []struct {
		name     string
		height   uint64
		accepted bool
	}{
		{"one-confirmation", 100, false},
		{"two-confirmations", 101, false},
		{"three-confirmations", 102, true},
		{"replay-after-finality", 103, true},
	} {
		t.Run(step.name, func(t *testing.T) {
			store, err := Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			rpc := &reconciliationRPC86{chainID: 31337, height: step.height, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
			run := store.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{Client: rpc, MinConfirmations: 3, Owner: "finality-909-" + step.name, LeaseTTL: 15 * time.Second, MaxClaims: 1})
			err = run(ctx)
			if step.accepted && err != nil {
				t.Fatalf("canonical recovery rejected: %v", err)
			}
			if !step.accepted && err == nil {
				t.Fatal("premature confirmation")
			}
			if rpc.sends != 0 {
				t.Fatalf("rebroadcasts=%d", rpc.sends)
			}
			var proofs, unresolved int
			if err := store.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil {
				t.Fatal(err)
			}
			if err := store.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&unresolved); err != nil {
				t.Fatal(err)
			}
			wantProofs, wantUnresolved := 0, 1
			if step.accepted {
				wantProofs, wantUnresolved = 1, 0
			}
			if proofs != wantProofs || unresolved != wantUnresolved {
				t.Fatalf("proofs=%d unresolved=%d; want %d/%d", proofs, unresolved, wantProofs, wantUnresolved)
			}
			lease, err := store.AcquireReconciliationFence(ctx, "post-909-"+step.name, time.Second)
			if err != nil {
				t.Fatalf("fence leaked: %v", err)
			}
			if err := store.ReleaseReconciliationFence(ctx, *lease); err != nil {
				t.Fatal(err)
			}
		})
	}
}
