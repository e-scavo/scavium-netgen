package sqlite

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"

	"github.com/ethereum/go-ethereum/crypto"
)

// Iter763-765: exercise the actual SQLite close/reopen boundary and prove
// rejected evidence cannot mutate a persisted signed attempt or request.
func TestSignedResolution765RestartAndEvidenceBoundary(t *testing.T) {
	ctx := context.Background()
	image, err := migratedTestSchemaImage()
	if err != nil {
		t.Fatal(err)
	}
	path := testDatabasePath(t, "recovery-765.db")
	if err := os.WriteFile(strings.SplitN(path, "?", 2)[0], image, 0600); err != nil {
		t.Fatal(err)
	}
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	from := crypto.PubkeyToAddress(key.PublicKey)
	tx := signedReconciliationTestTx(t, key)
	raw, err := tx.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES ('restart-765',?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, from.Hex()); err != nil {
		t.Fatal(err)
	}
	if err := s.PrepareSignedTransaction(ctx, "restart-765", tx.Hash(), raw, tx.Nonce(), from, 31337); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	good := chain.SignedAttemptInspection{Hash: tx.Hash(), ReceiptFound: true, Confirmed: true, BlockNumber: 100, BlockHash: common.HexToHash("0x1234"), GasUsed: 21000, Confirmations: 2}
	for _, tc := range []struct {
		name   string
		mutate func(*chain.SignedAttemptInspection)
	}{
		{"zero-block", func(e *chain.SignedAttemptInspection) { e.BlockNumber = 0 }},
		{"gas-over-limit", func(e *chain.SignedAttemptInspection) { e.GasUsed = tx.Gas() + 1 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bad := good
			tc.mutate(&bad)
			if err := s.ResolveConfirmedSignedAttempt(ctx, "restart-765", bad); err == nil {
				t.Fatal("invalid receipt evidence accepted")
			}
			var status string
			if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id='restart-765'`).Scan(&status); err != nil || status != "sending" {
				t.Fatalf("request changed: %q %v", status, err)
			}
			var unresolved, rows int
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id='restart-765' AND resolved_at IS NULL`).Scan(&unresolved); err != nil || unresolved != 1 {
				t.Fatalf("journal changed: %d %v", unresolved, err)
			}
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id='restart-765'`).Scan(&rows); err != nil || rows != 0 {
				t.Fatalf("transactions changed: %d %v", rows, err)
			}
		})
	}
	if err := s.ResolveConfirmedSignedAttempt(ctx, "restart-765", good); err != nil {
		t.Fatalf("valid recovery after restart: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id='restart-765'`).Scan(&status); err != nil || status != "confirmed" {
		t.Fatalf("persisted request: %q %v", status, err)
	}
	var resolved, rows int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id='restart-765' AND resolved_at IS NOT NULL`).Scan(&resolved); err != nil || resolved != 1 {
		t.Fatalf("persisted journal: %d %v", resolved, err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id='restart-765' AND status='confirmed'`).Scan(&rows); err != nil || rows != 1 {
		t.Fatalf("persisted payout: %d %v", rows, err)
	}
	if err := s.ResolveConfirmedSignedAttempt(ctx, "restart-765", good); err == nil {
		t.Fatal("duplicate resolution after restart accepted")
	}
}
