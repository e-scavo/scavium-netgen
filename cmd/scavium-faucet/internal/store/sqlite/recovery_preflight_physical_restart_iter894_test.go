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

// The worker preflight is the actual startup gate, not merely a journal reader.
// Across independent SQLite opens it must preserve a prepared payout after
// ambiguous RPC outcomes, and subsequently resolve only its original hash.
func TestRecovery894PreflightAcrossPhysicalRestartsAndAmbiguousRPC(t *testing.T) {
	ctx := context.Background()
	first, claim := setupSendingRPC235(t)
	var path, hash string
	if err := first.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	if err := first.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}

	rpc := &reconciliationRPC86{chainID: 31337, height: 105, receiptErr: ethereum.NotFound}
	for i, cause := range []error{ethereum.NotFound, errors.New("ambiguous RPC timeout")} {
		second, err := Open(path)
		if err != nil {
			t.Fatal(err)
		}
		rpc.receiptErr = cause
		cb := second.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{
			Client: rpc, MinConfirmations: 3, Owner: "restart-ambiguous-894", LeaseTTL: 15 * time.Second, MaxClaims: 1,
		})
		if err := cb(ctx); err == nil {
			t.Errorf("restart %d permitted payout with ambiguous receipt", i)
		}
		assertPendingWithoutProof320(t, second, claim)
		if rpc.sends != 0 {
			t.Errorf("restart %d rebroadcast payout", i)
		}
		if err := second.Close(); err != nil {
			t.Fatal(err)
		}
	}

	final, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	// final is explicitly closed before the post-confirmation restart.
	header := &types.Header{Number: big.NewInt(100)}
	rpc.receiptErr = nil
	rpc.header = header
	rpc.receipt = &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}
	cb := final.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{
		Client: rpc, MinConfirmations: 3, Owner: "restart-confirmed-894", LeaseTTL: 15 * time.Second, MaxClaims: 1,
	})
	if err := cb(ctx); err != nil {
		t.Fatalf("canonical recovery after restarts: %v", err)
	}
	if err := cb(ctx); err != nil {
		t.Fatalf("idempotent repeated preflight: %v", err)
	}
	var proofs, unresolved int
	if err := final.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil {
		t.Fatal(err)
	}
	if err := final.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&unresolved); err != nil {
		t.Fatal(err)
	}
	if proofs != 1 || unresolved != 0 || rpc.sends != 0 {
		t.Fatalf("proofs=%d unresolved=%d sends=%d", proofs, unresolved, rpc.sends)
	}
	// The next physical startup must also be idempotent: no duplicate proof and
	// no retransmission after the first canonical resolution was committed.
	if err := final.Close(); err != nil {
		t.Fatal(err)
	}
	after, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer after.Close()
	last := after.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{
		Client: rpc, MinConfirmations: 3, Owner: "restart-idempotent-894", LeaseTTL: 15 * time.Second, MaxClaims: 1,
	})
	if err := last(ctx); err != nil {
		t.Fatalf("post-confirmation physical restart: %v", err)
	}
	if err := after.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil {
		t.Fatal(err)
	}
	if proofs != 1 || rpc.sends != 0 {
		t.Fatalf("post-restart proofs=%d sends=%d", proofs, rpc.sends)
	}
}
