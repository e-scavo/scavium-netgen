package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Iter594: replay across actual SQLite close/reopen boundaries, not merely
// multiple callbacks sharing the same in-memory store handle.
func TestConfirmedRecovery594DurableRestartScenarios(t *testing.T) {
	for _, scenario := range []struct {
		name  string
		found bool
	}{{"canonical-success", true}, {"missing-receipt", false}} {
		t.Run(scenario.name, func(t *testing.T) {
			store, id := setupSendingRPC235(t)
			ctx := context.Background()
			var hash, path string
			var seq int
			var dbname string
			if err := store.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
				t.Fatal(err)
			}
			if err := store.db.QueryRowContext(ctx, `PRAGMA database_list`).Scan(&seq, &dbname, &path); err != nil {
				t.Fatal(err)
			}
			if err := store.Close(); err != nil {
				t.Fatal(err)
			}
			header := &types.Header{Number: big.NewInt(100)}
			rpc := &reconciliationRPC86{chainID: 31337, height: 105, header: header}
			if scenario.found {
				rpc.receipt = &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}
			} else {
				rpc.receiptErr = ethereum.NotFound
			}
			for restart := 0; restart < 3; restart++ {
				reopened, err := Open(path)
				if err != nil {
					t.Fatal(err)
				}
				cb := reopened.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{Client: rpc, MinConfirmations: 3, Owner: scenario.name + string(rune('a'+restart)), LeaseTTL: 15 * time.Second, MaxClaims: 1})
				result := cb(ctx)
				if scenario.found && result != nil {
					t.Errorf("restart %d canonical recovery: %v", restart, result)
				}
				if !scenario.found && result == nil {
					t.Errorf("restart %d uncertain payout accepted", restart)
				}
				var status string
				if err := reopened.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
					t.Error(err)
				}
				want := "sending"
				if scenario.found {
					want = "confirmed"
				}
				if status != want {
					t.Errorf("restart %d status=%q want=%q", restart, status, want)
				}
				count, err := reopened.UnresolvedSignedTransactionCount(ctx)
				if err != nil {
					t.Error(err)
				}
				expected := 1
				if scenario.found {
					expected = 0
				}
				if count != expected {
					t.Errorf("restart %d unresolved=%d want=%d", restart, count, expected)
				}
				if err := reopened.Close(); err != nil {
					t.Fatal(err)
				}
			}
			if rpc.sends != 0 {
				t.Fatalf("recovery broadcast %d times", rpc.sends)
			}
		})
	}
}
