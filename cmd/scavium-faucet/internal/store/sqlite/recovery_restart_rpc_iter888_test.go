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

// TestRecovery888AmbiguousRPCAcrossTwoPhysicalRestarts exercises the worker
// preflight, rather than only the lower-level receipt reconciler. An unknown
// broadcast outcome survives two separate process-style database reopenings.
// Only a canonical receipt can complete the original signed payout.
func TestRecovery888AmbiguousRPCAcrossTwoPhysicalRestarts(t *testing.T) {
	ctx := context.Background()
	s, id := setupSendingRPC235(t)
	var path, hash string
	if err := s.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}

	// First restart: the provider cannot find the receipt. That is not proof
	// that the signed transaction was never broadcast.
	first, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	missing := &reconciliationRPC86{chainID: 31337, height: 105, receiptErr: ethereum.NotFound}
	firstPreflight := first.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{Client: missing, MinConfirmations: 3, Owner: "unknown-888", LeaseTTL: time.Second, MaxClaims: 1})
	if err := firstPreflight(ctx); err == nil {
		t.Fatal("unknown broadcast outcome accepted")
	}
	assertPendingWithoutProof320(t, first, id)
	if missing.sends != 0 {
		t.Fatal("missing receipt caused a second broadcast")
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}

	// Second restart: a transient RPC error must not clear the journal either.
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	outage := &reconciliationRPC86{chainID: 31337, height: 105, receiptErr: errors.New("provider unavailable")}
	secondPreflight := second.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{Client: outage, MinConfirmations: 3, Owner: "outage-888", LeaseTTL: time.Second, MaxClaims: 1})
	if err := secondPreflight(ctx); err == nil {
		t.Fatal("RPC outage accepted")
	}
	assertPendingWithoutProof320(t, second, id)
	if outage.sends != 0 {
		t.Fatal("RPC outage caused broadcast")
	}
	if err := second.Close(); err != nil {
		t.Fatal(err)
	}

	// Third restart: the exact durable transaction hash appears in a canonical
	// successful receipt. Only then can the reservation be resolved.
	third, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer third.Close()
	header := &types.Header{Number: big.NewInt(100)}
	confirmed := &reconciliationRPC86{chainID: 31337, height: 105, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	confirmedPreflight := third.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{Client: confirmed, MinConfirmations: 3, Owner: "confirmed-888", LeaseTTL: 15 * time.Second, MaxClaims: 1})
	if err := confirmedPreflight(ctx); err != nil {
		t.Fatalf("canonical recovery: %v", err)
	}
	if err := confirmedPreflight(ctx); err != nil {
		t.Fatalf("idempotent canonical recovery: %v", err)
	}
	var status string
	if err := third.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil || status != "confirmed" {
		t.Fatalf("status=%q err=%v", status, err)
	}
	var proofs, unresolved int
	if err := third.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, id).Scan(&proofs); err != nil {
		t.Fatal(err)
	}
	if err := third.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, id).Scan(&unresolved); err != nil {
		t.Fatal(err)
	}
	if proofs != 1 || unresolved != 0 || confirmed.sends != 0 {
		t.Fatalf("proofs=%d unresolved=%d sends=%d", proofs, unresolved, confirmed.sends)
	}
}

// A second independent process must not run a worker preflight while the
// first process owns the recovery fence, even after a physical reopen.
func TestRecovery888IndependentHandleCannotStealLiveFence(t *testing.T) {
	ctx := context.Background()
	s, id := setupSendingRPC235(t)
	var path string
	if err := s.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	token, err := s.AcquireReconciliationFence(ctx, "original-888", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	other, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	rpc := &reconciliationRPC86{chainID: 31337, height: 105, receiptErr: ethereum.NotFound}
	cb := other.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{Client: rpc, MinConfirmations: 3, Owner: "competitor-888", LeaseTTL: time.Second, MaxClaims: 1})
	if err := cb(ctx); err == nil {
		t.Fatal("live fence stolen")
	}
	assertPendingWithoutProof320(t, other, id)
	if rpc.sends != 0 {
		t.Fatal("competitor broadcast payout")
	}
	if err := s.ReleaseReconciliationFence(ctx, *token); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if err := cb(ctx); err == nil {
		t.Fatal("unknown receipt accepted after fence release")
	}
	assertPendingWithoutProof320(t, other, id)
	if rpc.sends != 0 {
		t.Fatal("competitor broadcast after release")
	}
}
