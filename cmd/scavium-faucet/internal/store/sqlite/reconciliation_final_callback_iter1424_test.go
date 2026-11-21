package sqlite

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
)

// A callback can observe a previously valid inventory while another SQLite
// writer changes resolved evidence. A lease alone cannot certify that history.
func TestRenewingFinalCallback1424RejectsHistoricalMutation(t *testing.T) {
	s, _ := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	hash, signed, sender := signedFixture93(t, 1424)
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES('historical1424',?,'1','confirmed','2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`, common.HexToAddress("0x1234").Hex()); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES('historical1424',?,?,1424,?,31337,'2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`, hash.Hex(), signed, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err := s.inspectRecoveryPreflightInventory424(ctx); err != nil {
		t.Fatal(err)
	}
	called := false
	rpc := &reconciliationRPC86{chainID: 31337, height: 102, receiptErr: ethereum.NotFound}
	_, err := s.reconcileConfirmedSignedTransactionsRenewingWithCheck423(ctx, rpc, 3, "final-callback-1424", 3*time.Second, 1, func(context.Context) error {
		called = true
		_, e := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET sender_address=? WHERE claim_id='historical1424'`, (common.Address{}).Hex())
		return e
	})
	if !called {
		t.Fatal("final callback not invoked")
	}
	if err == nil || !strings.Contains(err.Error(), "inventory changed during final inspection") {
		t.Fatalf("expected inventory rejection, got %v", err)
	}
	if rpc.sends != 0 {
		t.Fatal("unexpected broadcast")
	}
	token, e := s.AcquireReconciliationFence(ctx, "after-1424", time.Second)
	if e != nil {
		t.Fatalf("lease not released: %v", e)
	}
	if e := s.ReleaseReconciliationFence(ctx, *token); e != nil {
		t.Fatal(e)
	}
}

// Iter1425: the final callback can fail independently of SQLite corruption.
// Its error must propagate and the exact lease must be released; it must not
// convert an otherwise successful recovery pass into a success response.
func TestRenewingFinalCallback1425PropagatesFailureAndReleasesFence(t *testing.T) {
	s, _ := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	rpc := &reconciliationRPC86{chainID: 31337, height: 102, receiptErr: ethereum.NotFound}
	expected := errors.New("final inspection deliberately failed")
	called := 0
	_, err := s.reconcileConfirmedSignedTransactionsRenewingWithCheck423(ctx, rpc, 3, "callback-failure-1425", 3*time.Second, 1, func(context.Context) error {
		called++
		return expected
	})
	if called != 1 || !errors.Is(err, expected) {
		t.Fatalf("callback count=%d error=%v", called, err)
	}
	if rpc.sends != 0 {
		t.Fatal("unexpected broadcast")
	}
	token, e := s.AcquireReconciliationFence(ctx, "after-1425", time.Second)
	if e != nil {
		t.Fatalf("lease not released: %v", e)
	}
	if e := s.ReleaseReconciliationFence(ctx, *token); e != nil {
		t.Fatal(e)
	}
}
