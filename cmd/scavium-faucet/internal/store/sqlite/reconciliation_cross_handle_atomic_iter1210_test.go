package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// A failure after inserting the canonical confirmation proof must roll back
// the entire payment transition, even when another SQLite handle observes it.
func TestRecovery1210CrossHandleAtomicConfirmationFailureAndRetry(t *testing.T) {
	crossHandleAtomic1210(t, `CREATE TRIGGER fail_1210 BEFORE UPDATE OF status ON requests WHEN NEW.status='confirmed' BEGIN SELECT RAISE(ABORT,'injected final transition failure'); END`)
}

func TestRecovery1211CrossHandleJournalResolutionFailureAndRetry(t *testing.T) {
	crossHandleAtomic1210(t, `CREATE TRIGGER fail_1210 BEFORE UPDATE OF resolved_at ON signed_transaction_attempts WHEN NEW.resolved_at IS NOT NULL BEGIN SELECT RAISE(ABORT,'injected journal resolution failure'); END`)
}

func crossHandleAtomic1210(t *testing.T, trigger string) {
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
	writer, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	observer, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer observer.Close()
	token, err := writer.AcquireReconciliationFence(ctx, "atomic-1210", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100), Extra: []byte("atomic-1210")}
	rpc := &reconciliationRPC86{chainID: 31337, height: 110, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	if _, err := observer.db.ExecContext(ctx, trigger); err != nil {
		t.Fatal(err)
	}
	if err := writer.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 3, *token); err == nil {
		t.Fatal("confirmation succeeded despite injected failure")
	}
	assertPendingWithoutProof320(t, writer, claim)
	assertPendingWithoutProof320(t, observer, claim)
	if rpc.sends != 0 {
		t.Fatalf("failed resolution rebroadcast %d", rpc.sends)
	}
	if _, err := observer.db.ExecContext(ctx, `DROP TRIGGER fail_1210`); err != nil {
		t.Fatal(err)
	}
	if err := writer.ReleaseReconciliationFence(ctx, *token); err != nil {
		t.Fatal(err)
	}
	next, err := observer.AcquireReconciliationFence(ctx, "successor-1210", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	defer observer.ReleaseReconciliationFence(context.Background(), *next)
	if next.Generation <= token.Generation {
		t.Fatalf("fence generation did not advance: %d -> %d", token.Generation, next.Generation)
	}
	if err := observer.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 3, *next); err != nil {
		t.Fatal(err)
	}
	var proofs, unresolved int
	if err := writer.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil {
		t.Fatal(err)
	}
	if err := writer.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&unresolved); err != nil {
		t.Fatal(err)
	}
	got, err := writer.GetClaim(ctx, claim)
	if err != nil {
		t.Fatal(err)
	}
	if proofs != 1 || unresolved != 0 || string(got.Status) != "confirmed" || rpc.sends != 0 {
		t.Fatalf("proofs=%d unresolved=%d claim=%s sends=%d", proofs, unresolved, got.Status, rpc.sends)
	}
}
