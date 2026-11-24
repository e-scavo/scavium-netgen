package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
)

// Iter2281: Ack must not commit a payout when an AFTER INSERT trigger
// corrupts an unrelated, previously signed journal entry.
func TestAck2281RejectsSiblingJournalRewrite(t *testing.T) {
	for _, mutation := range []struct{ name, sql string }{
		{"prepared-time", "prepared_at='2000-01-01T00:00:00Z'"},
		{"signed-bytes", "signed_tx=X'123456'"},
		{"hash-type", "tx_hash=CAST(tx_hash AS BLOB)"},
		{"resolution-nul", "resolved_at=resolved_at || char(0) || 'hidden'"},
	} {
		t.Run(mutation.name, func(t *testing.T) { runAck2281SiblingMutation(t, mutation.sql) })
	}
}

func runAck2281SiblingMutation(t *testing.T, assignment string) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, id := range []string{"ack2281-current", "ack2281-sibling"} {
		if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, common.HexToAddress("0x1234").Hex()); err != nil {
			t.Fatal(err)
		}
	}
	otherHash, otherSigned, otherSender := signedFixture93(t, 13)
	if err := s.PrepareSignedTransaction(ctx, "ack2281-sibling", otherHash, otherSigned, 13, otherSender, 31337); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at=prepared_at WHERE claim_id='ack2281-sibling'`); err != nil {
		t.Fatal(err)
	}
	hash, signed, sender := signedFixture93(t, 12)
	if err := s.PrepareSignedTransaction(ctx, "ack2281-current", hash, signed, 12, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER ack2281_corrupt AFTER INSERT ON transactions BEGIN UPDATE signed_transaction_attempts SET `+assignment+` WHERE claim_id='ack2281-sibling'; END`); err != nil {
		t.Fatal(err)
	}
	if err := s.Ack(ctx, "ack2281-current", domain.Transaction{Hash: hash}); err == nil {
		t.Fatal("Ack accepted sibling journal rewrite")
	}
	var status string
	var rows int
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id='ack2281-current'`).Scan(&status); err != nil {
		t.Fatal(err)
	}

	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM transactions WHERE request_id='ack2281-current'`).Scan(&rows); err != nil {
		t.Fatal(err)
	}
	if status != "sending" || rows != 0 {
		t.Fatalf("rollback failed status=%q rows=%d", status, rows)
	}
	if _, err := s.db.ExecContext(ctx, `DROP TRIGGER ack2281_corrupt`); err != nil {
		t.Fatal(err)
	}
	if err := s.Ack(ctx, "ack2281-current", domain.Transaction{Hash: hash}); err != nil {
		t.Fatalf("legitimate retry: %v", err)
	}
}
