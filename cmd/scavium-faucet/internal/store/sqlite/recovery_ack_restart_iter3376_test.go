package sqlite

import (
	"context"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
)

// 3376: a durable unresolved signed journal can only become a confirmed
// payout after a canonical receipt is supplied following a SQLite restart.
// This exercises the real persistence and resolution transaction, not RPC.
func TestRecovery3376RestartCanonicalResolution(t *testing.T) {
	ctx := context.Background()
	s, id := setupSendingRPC235(t)
	var path string
	if err := s.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	hash, _, err := s.SignedTransactionAttempt(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	proof := chain.SignedAttemptInspection{Hash: hash, ReceiptFound: true, Confirmed: true, BlockNumber: 101, BlockHash: common.HexToHash("0x1234"), GasUsed: 21000, Confirmations: 3}
	bad := proof
	bad.Hash = common.HexToHash("0xbeef")
	if err := reopened.ResolveConfirmedSignedAttempt(ctx, id, bad); err == nil {
		t.Fatal("wrong receipt accepted")
	}
	pending, err := reopened.ListUnresolvedSignedAttempts(ctx)
	if err != nil || len(pending) != 1 {
		t.Fatalf("journal changed after invalid proof: %d %v", len(pending), err)
	}
	if err := reopened.ResolveConfirmedSignedAttempt(ctx, id, proof); err != nil {
		t.Fatalf("canonical resolution: %v", err)
	}
	if err := reopened.Close(); err != nil {
		t.Fatal(err)
	}
	final, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer final.Close()
	var status string
	if err := final.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil || status != "confirmed" {
		t.Fatalf("durable status %q %v", status, err)
	}
	var transactions, unresolved int
	if err := final.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id=?`, id).Scan(&transactions); err != nil {
		t.Fatal(err)
	}
	if err := final.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, id).Scan(&unresolved); err != nil {
		t.Fatal(err)
	}
	if transactions != 1 || unresolved != 0 {
		t.Fatalf("non-atomic persisted resolution: tx=%d unresolved=%d", transactions, unresolved)
	}
	if err := final.ResolveConfirmedSignedAttempt(ctx, id, proof); err == nil {
		t.Fatal("duplicate recovery accepted")
	}
}

// 3377: a canceled recovery must not consume the journal or mutate the
// request. A fresh process-like connection may subsequently resolve it.
func TestRecovery3377CanceledResolutionSurvivesRestart(t *testing.T) {
	ctx := context.Background()
	s, id := setupSendingRPC235(t)
	var path string
	if err := s.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	hash, _, err := s.SignedTransactionAttempt(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	next, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	proof := chain.SignedAttemptInspection{Hash: hash, ReceiptFound: true, Confirmed: true, BlockNumber: 102, BlockHash: common.HexToHash("0x1234"), GasUsed: 21000, Confirmations: 3}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if err := next.ResolveConfirmedSignedAttempt(canceled, id, proof); err == nil {
		t.Fatal("canceled resolution accepted")
	}
	if err := next.Close(); err != nil {
		t.Fatal(err)
	}
	final, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer final.Close()
	var status string
	if err := final.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("cancellation mutated claim: %q %v", status, err)
	}
	pending, err := final.ListUnresolvedSignedAttempts(ctx)
	if err != nil || len(pending) != 1 {
		t.Fatalf("cancellation consumed journal: %d %v", len(pending), err)
	}
	if err := final.ResolveConfirmedSignedAttempt(ctx, id, proof); err != nil {
		t.Fatalf("fresh resolution failed: %v", err)
	}
}
