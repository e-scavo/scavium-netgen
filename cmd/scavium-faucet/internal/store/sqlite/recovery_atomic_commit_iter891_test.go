package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// A SQLite failure after the canonical receipt has been inspected must not
// leave a confirmation proof without the corresponding request/journal state.
// Reopening the physical database and retrying the original signed hash must
// remain possible, without any second broadcast.
func TestRecovery891AtomicRollbackAndPhysicalRestart(t *testing.T) {
	for _, tc := range []struct{ name, trigger string }{
		{"proof-insert", `CREATE TRIGGER fail_confirmation_891 BEFORE INSERT ON reconciliation_confirmations BEGIN SELECT RAISE(ABORT, 'injected proof write failure'); END`},
		{"request-transition", `CREATE TRIGGER fail_confirmation_891 BEFORE UPDATE OF status ON requests WHEN NEW.status='confirmed' BEGIN SELECT RAISE(ABORT, 'injected request transition failure'); END`},
		{"transaction-insert", `CREATE TRIGGER fail_confirmation_891 BEFORE INSERT ON transactions WHEN NEW.status='confirmed' BEGIN SELECT RAISE(ABORT, 'injected transaction insert failure'); END`},
		{"journal-resolution", `CREATE TRIGGER fail_confirmation_891 BEFORE UPDATE OF resolved_at ON signed_transaction_attempts WHEN NEW.resolved_at IS NOT NULL BEGIN SELECT RAISE(ABORT, 'injected journal resolution failure'); END`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			first, claim := setupSendingRPC235(t)
			var path, hash string
			if err := first.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
				t.Fatal(err)
			}
			if err := first.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
				t.Fatal(err)
			}
			token, err := first.AcquireReconciliationFence(ctx, "failure-owner-891", time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			header := &types.Header{Number: big.NewInt(100)}
			rpc := &reconciliationRPC86{chainID: 31337, height: 110, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
			if _, err := first.db.ExecContext(ctx, tc.trigger); err != nil {
				t.Fatal(err)
			}
			if err := first.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 3, *token); err == nil {
				t.Fatal("injected SQLite failure unexpectedly committed confirmation")
			}
			assertPendingWithoutProof320(t, first, claim)
			if rpc.sends != 0 {
				t.Fatal("failed confirmation rebroadcast payout")
			}
			if _, err := first.db.ExecContext(ctx, `DROP TRIGGER fail_confirmation_891`); err != nil {
				t.Fatal(err)
			}
			if err := first.ReleaseReconciliationFence(ctx, *token); err != nil {
				t.Fatal(err)
			}
			if err := first.Close(); err != nil {
				t.Fatal(err)
			}
			reopened, err := Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer reopened.Close()
			assertPendingWithoutProof320(t, reopened, claim)
			next, err := reopened.AcquireReconciliationFence(ctx, "retry-owner-891", time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			defer reopened.ReleaseReconciliationFence(context.Background(), *next)
			if err := reopened.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 3, *next); err != nil {
				t.Fatalf("recovery after rolled-back commit: %v", err)
			}
			var proofs, pending int
			if err := reopened.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil {
				t.Fatal(err)
			}
			if err := reopened.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&pending); err != nil {
				t.Fatal(err)
			}
			if proofs != 1 || pending != 0 || rpc.sends != 0 {
				t.Fatalf("proofs=%d pending=%d broadcasts=%d", proofs, pending, rpc.sends)
			}
		})
	}
}
