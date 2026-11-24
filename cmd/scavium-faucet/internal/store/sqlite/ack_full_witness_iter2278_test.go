package sqlite

import (
	"context"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2278-2280: every field persisted by Ack is a payout witness, not just
// hash/recipient. Each malicious trigger must abort atomically, preserving
// the sending reservation and unresolved signed journal for a clean retry.
func TestAck2278CompleteTransactionWitness(t *testing.T) {
	for _, tc := range []struct{ name, assignment string }{
		{"sender", "from_address='0x000000000000000000000000000000000000bEEF'"},
		{"value", "value_wei='999999'"},
		{"token", "token_symbol='FAKE'"},
		{"status", "status=CAST(NEW.status AS BLOB)"},
		{"block", "block_number=23"},
		{"gas", "gas_used=42"},
		{"created", "created_at='1999-01-01T00:00:00Z'"},
		{"updated", "updated_at=CAST(NEW.updated_at AS BLOB)"},
		{"nul", "token_symbol=NEW.token_symbol || char(0) || 'hidden'"},
		{"nonce-type", "block_number=CAST(NEW.block_number AS BLOB)"},
		{"decimals-type", "token_decimals=CAST(NEW.token_decimals AS BLOB)"},
		{"token-address", "token_address='0x000000000000000000000000000000000000bEEF'"},
		{"token-id", "token_id=NEW.token_id || char(0) || 'x'"},
		{"token-type", "token_type='fake'"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			id := "ack2278-" + tc.name
			if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, common.HexToAddress("0x1234").Hex()); err != nil {
				t.Fatal(err)
			}
			hash, signed, sender := signedFixture93(t, 12)
			if err := s.PrepareSignedTransaction(ctx, id, hash, signed, 12, sender, 31337); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER ack2278_corrupt AFTER INSERT ON transactions BEGIN UPDATE transactions SET `+tc.assignment+` WHERE request_id=NEW.request_id; END`); err != nil {
				t.Fatal(err)
			}
			if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); err == nil {
				t.Fatal("Ack accepted mutated transaction evidence")
			}
			var status string
			var pending, rows int
			if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
				t.Fatal(err)
			}
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, id).Scan(&pending); err != nil {
				t.Fatal(err)
			}
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id=?`, id).Scan(&rows); err != nil {
				t.Fatal(err)
			}
			if status != "sending" || pending != 1 || rows != 0 {
				t.Fatalf("non-atomic rollback: status=%q pending=%d rows=%d", status, pending, rows)
			}
			if _, err := s.db.ExecContext(ctx, `DROP TRIGGER ack2278_corrupt`); err != nil {
				t.Fatal(err)
			}
			if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); err != nil {
				t.Fatalf("valid retry: %v", err)
			}
		})
	}
}
