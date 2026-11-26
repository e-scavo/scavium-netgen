package sqlite

import (
	"context"
	"errors"
	"math/big"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// A canonical successful receipt may resolve a signed payout, but the
// preflight must never resubmit it and must leave no sending reservation.
func TestConfirmedPreflight427CanonicalSuccessAndIdempotentRestart(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	var hash string
	if err := s.db.QueryRowContext(context.Background(), `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	rpc := &reconciliationRPC86{chainID: 31337, height: 105, header: header, receipt: &types.Receipt{BlockNumber: big.NewInt(100), BlockHash: header.Hash(), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	// Read the canonical hash from the durable journal, not from an assumed nonce.
	rpc.receipt.TxHash = common.HexToHash(hash)
	cb := s.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{Client: rpc, MinConfirmations: 3, Owner: "canonical-427", LeaseTTL: time.Second, MaxClaims: 1})
	if err := cb(context.Background()); err != nil {
		t.Fatalf("canonical preflight: %v", err)
	}
	if err := cb(context.Background()); err != nil {
		t.Fatalf("repeated preflight: %v", err)
	}
	var status string
	if err := s.db.QueryRowContext(context.Background(), `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "confirmed" {
		t.Fatalf("unexpected payout status %q", status)
	}
	remaining, err := s.UnresolvedSignedTransactionCount(context.Background())
	if err != nil || remaining != 0 {
		t.Fatalf("unresolved journal=%d err=%v", remaining, err)
	}
	if rpc.sends != 0 {
		t.Fatalf("reconciliation broadcast %d times", rpc.sends)
	}
}

func TestConfirmedPreflight427ReceiptNotFoundPreservesSendingAndJournal(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	rpc := &reconciliationRPC86{chainID: 31337, height: 105, receiptErr: ethereum.NotFound}
	cb := s.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{Client: rpc, MinConfirmations: 3, Owner: "notfound-427", LeaseTTL: time.Second, MaxClaims: 1})
	for i := 0; i < 2; i++ {
		if err := cb(context.Background()); err == nil {
			t.Fatal("missing receipt incorrectly authorized new payouts")
		}
	}
	var status string
	if err := s.db.QueryRowContext(context.Background(), `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "sending" {
		t.Fatalf("uncertain payout changed status to %q", status)
	}
	count, err := s.UnresolvedSignedTransactionCount(context.Background())
	if err != nil || count != 1 {
		t.Fatalf("uncertain journal count=%d err=%v", count, err)
	}
	if rpc.sends != 0 {
		t.Fatal("preflight rebroadcast uncertain transaction")
	}
}

func TestConfirmedPreflight427RPCErrorDoesNotClearReservation(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	rpc := &reconciliationRPC86{chainID: 31337, height: 105, receiptErr: errors.New("upstream unavailable")}
	cb := s.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{Client: rpc, MinConfirmations: 3, Owner: "rpcerror-427", LeaseTTL: time.Second, MaxClaims: 1})
	if err := cb(context.Background()); err == nil {
		t.Fatal("RPC failure allowed payouts")
	}
	evidence, err := s.InspectSendingRecoveryEvidence(context.Background())
	if err != nil || len(evidence) != 1 || evidence[0].ClaimID != id || evidence[0].Classification != SendingUnresolvedJournal {
		t.Fatalf("lost uncertain evidence: %+v %v", evidence, err)
	}
	if rpc.sends != 0 {
		t.Fatal("RPC failure triggered broadcast")
	}
	token, err := s.AcquireReconciliationFence(context.Background(), "after-rpcerror-427", time.Second)
	if err != nil {
		t.Fatalf("lease leaked: %v", err)
	}
	if err := s.ReleaseReconciliationFence(context.Background(), *token); err != nil {
		t.Fatal(err)
	}
}

func TestConfirmedPreflight427CorruptJournalDoesNotWriteObservations(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	if _, err := s.db.ExecContext(context.Background(), `UPDATE signed_transaction_attempts SET tx_hash='not-a-hash' WHERE claim_id=?`, id); err != nil {
		// Immutable signed journal rejects corruption at write time.
		return
	}
	rpc := &reconciliationRPC86{chainID: 31337, height: 105, receiptErr: ethereum.NotFound}
	cb := s.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{Client: rpc, MinConfirmations: 3, Owner: "corrupt-427", LeaseTTL: time.Second, MaxClaims: 1})
	if err := cb(context.Background()); err == nil || !strings.Contains(err.Error(), "list signed attempts") {
		t.Fatalf("corrupt journal not rejected before RPC: %v", err)
	}
	var count int
	if err := s.db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM reconciliation_observations WHERE claim_id=?`, id).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 || rpc.sends != 0 {
		t.Fatalf("corruption caused side effects: observations=%d sends=%d", count, rpc.sends)
	}
}

// A receipt from a noncanonical block cannot authorize clearing the durable
// reservation, even if its transaction hash and success status look valid.
func TestConfirmedPreflight428NoncanonicalReceiptFailsClosed(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	var hash string
	if err := s.db.QueryRowContext(context.Background(), `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	canonical := &types.Header{Number: big.NewInt(100)}
	orphaned := &types.Header{Number: big.NewInt(100), Extra: []byte("orphaned")}
	rpc := &reconciliationRPC86{chainID: 31337, height: 105, header: canonical, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: orphaned.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	cb := s.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{Client: rpc, MinConfirmations: 3, Owner: "noncanonical-428", LeaseTTL: time.Second, MaxClaims: 1})
	if err := cb(context.Background()); err == nil {
		t.Fatal("noncanonical receipt authorized payouts")
	}
	var status string
	if err := s.db.QueryRowContext(context.Background(), `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "sending" {
		t.Fatalf("noncanonical receipt changed claim to %q", status)
	}
	count, err := s.UnresolvedSignedTransactionCount(context.Background())
	if err != nil || count != 1 {
		t.Fatalf("journal lost after reorg: count=%d err=%v", count, err)
	}
	if rpc.sends != 0 {
		t.Fatal("noncanonical receipt triggered broadcast")
	}
}

// Renewal is exercised by the opt-in worker preflight, not only by the public
// reconciliation API. A slow missing-receipt RPC must stay ambiguous.
func TestConfirmedPreflight429SlowRPCLeaseRenewalStillFailsClosed(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	rpc := &slowReceiptRPC352{reconciliationRPC86: &reconciliationRPC86{chainID: 31337, height: 102, receiptErr: ethereum.NotFound}, delay: 650 * time.Millisecond}
	cb := s.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{Client: rpc, MinConfirmations: 3, Owner: "slow-rpc-429", LeaseTTL: 450 * time.Millisecond, MaxClaims: 1})
	if err := cb(context.Background()); err == nil {
		t.Fatal("slow missing receipt allowed payouts")
	}
	assertPendingWithoutProof320(t, s, id)
	if rpc.sends != 0 {
		t.Fatal("slow RPC triggered broadcast")
	}
	token, err := s.AcquireReconciliationFence(context.Background(), "after-slow-429", time.Second)
	if err != nil {
		t.Fatalf("preflight leaked renewed fence: %v", err)
	}
	if err := s.ReleaseReconciliationFence(context.Background(), *token); err != nil {
		t.Fatal(err)
	}
}
