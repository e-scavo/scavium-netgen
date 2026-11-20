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

// Fault injection is performed by SQLite itself, inside the production
// ResolveConfirmedSignedAttemptFenced transaction, not a surrogate write.
func TestFence1079ProductionResolutionAtomicOnSQLiteFault(t *testing.T) {
	for _, tc := range []struct{ name, trigger string }{
		{"transaction-insert", `CREATE TRIGGER fault1079 BEFORE INSERT ON transactions BEGIN SELECT RAISE(ABORT,'fault1079 transactions'); END`},
		{"journal-resolution", `CREATE TRIGGER fault1079 BEFORE UPDATE OF resolved_at ON signed_transaction_attempts BEGIN SELECT RAISE(ABORT,'fault1079 journal'); END`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, id := setupSendingRPC235(t)
			defer s.Close()
			ctx := context.Background()
			token, err := s.AcquireReconciliationFence(ctx, "atomic-1079", time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			var hash string
			if err = s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
				t.Fatal(err)
			}
			header := &types.Header{Number: big.NewInt(100)}
			rpc := &reconciliationRPC86{chainID: 31337, height: 110, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
			if _, err = s.db.ExecContext(ctx, tc.trigger); err != nil {
				t.Fatal(err)
			}
			if err = s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, id, 3, *token); err == nil || !strings.Contains(err.Error(), "fault1079") {
				t.Fatalf("expected injected SQLite failure, got %v", err)
			}
			assertPendingWithoutProof320(t, s, id)
			var resolved int
			if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NOT NULL`, id).Scan(&resolved); err != nil || resolved != 0 {
				t.Fatalf("journal resolved=%d err=%v", resolved, err)
			}
			var txCount int
			if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id=?`, id).Scan(&txCount); err != nil || txCount != 0 {
				t.Fatalf("transactions=%d err=%v", txCount, err)
			}
			if _, err = s.db.ExecContext(ctx, `DROP TRIGGER fault1079`); err != nil {
				t.Fatal(err)
			}
			if err = s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, id, 3, *token); err != nil {
				t.Fatalf("recovery after injected failure: %v", err)
			}
			assertSingleConfirmation1076(t, s, id)
			if rpc.sends != 0 {
				t.Fatal("payment retransmitted")
			}
		})
	}
}
