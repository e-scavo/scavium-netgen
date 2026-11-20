package sqlite

import (
	"context"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"

	"github.com/ethereum/go-ethereum/common"
)

// Iter769: invalid operator inputs must fail before any SQLite writes.
func TestFencedResolution771RejectsInvalidOperatorInputs(t *testing.T) {
	var missing *Store
	evidence := chain.SignedAttemptInspection{Hash: common.HexToHash("0x1234"), BlockHash: common.HexToHash("0xabcd"), ReceiptFound: true, Confirmed: true, Confirmations: 2, BlockNumber: 100, GasUsed: 21000}
	token := ReconciliationFence{Owner: "operator", Generation: 1}
	if err := missing.ResolveConfirmedSignedAttemptFenced(context.Background(), "claim", 1, token, evidence); err == nil {
		t.Fatal("nil store accepted")
	}
	s := openTempStore(t)
	defer s.Close()
	if err := s.ResolveConfirmedSignedAttemptFenced(nil, "claim", 1, token, evidence); err == nil {
		t.Fatal("nil context accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := s.ResolveConfirmedSignedAttemptFenced(ctx, "claim", 1, token, evidence); err != context.Canceled {
		t.Fatalf("canceled context: %v", err)
	}
	bad := evidence
	bad.BlockNumber = 0
	if err := s.ResolveConfirmedSignedAttemptFenced(context.Background(), "claim", 1, token, bad); err == nil {
		t.Fatal("genesis block evidence accepted")
	}
}

// Iter770-771: a request with no unresolved signed journal must never
// transition to confirmed or create a payout movement.
func TestResolution771RejectsMissingJournalWithoutWrites(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	_, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES ('missing-771','0x0000000000000000000000000000000000001234','1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`)
	if err != nil {
		t.Fatal(err)
	}
	evidence := chain.SignedAttemptInspection{Hash: common.HexToHash("0x1234"), ReceiptFound: true, Confirmed: true, Confirmations: 2, BlockNumber: 100, BlockHash: common.HexToHash("0x1234"), GasUsed: 21000}
	if err := s.ResolveConfirmedSignedAttempt(ctx, "missing-771", evidence); err == nil {
		t.Fatal("missing journal resolved")
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id='missing-771'`).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("request changed: %q %v", status, err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id='missing-771'`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("movement inserted: %d %v", count, err)
	}
}
