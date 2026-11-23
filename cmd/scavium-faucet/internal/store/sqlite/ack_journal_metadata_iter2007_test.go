package sqlite

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2007-2008: corrupt journal metadata must not authorize Ack, even if
// the hash and preparation timestamps are intact. Repair must be recoverable.
func TestAck2007RejectsCorruptSignedMetadata(t *testing.T) {
	cases := []struct {
		name, column string
		bad          any
	}{
		{"signed_text", "signed_tx", "not-a-blob"},
		{"signed_empty", "signed_tx", []byte{}},
		{"nonce_blob", "nonce", []byte("7")},
		{"nonce_negative", "nonce", -1},
		{"chain_blob", "chain_id", []byte("31337")},
		{"chain_zero", "chain_id", 0},
		{"sender_blob", "sender_address", []byte(common.HexToAddress("0x1234").Hex())},
		{"sender_zero", "sender_address", common.Address{}.Hex()},
		{"sender_malformed", "sender_address", "0x1234"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			id := "ack-metadata-2007"
			if _, err := s.db.ExecContext(ctx, `INSERT INTO requests (id,address,amount_wei,status,created_at,updated_at) VALUES (?, ?, '1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, common.HexToAddress("0x1234").Hex()); err != nil {
				t.Fatal(err)
			}
			hash, signed, sender := signedFixture93(t, 7)
			if err := s.PrepareSignedTransaction(ctx, id, hash, signed, 7, sender, 31337); err != nil {
				t.Fatal(err)
			}
			var original any
			if err := s.db.QueryRowContext(ctx, `SELECT `+tc.column+` FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&original); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET `+tc.column+`=? WHERE claim_id=?`, tc.bad, id); err != nil {
				t.Fatal(err)
			}
			if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); !errors.Is(err, ErrUnresolvedSignedTransaction) {
				t.Fatalf("corrupt metadata accepted: %v", err)
			}
			var status string
			var unresolved int
			if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
				t.Fatal(err)
			}
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, id).Scan(&unresolved); err != nil {
				t.Fatal(err)
			}
			if status != "sending" || unresolved != 1 {
				t.Fatalf("partial mutation status=%q unresolved=%d", status, unresolved)
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET `+tc.column+`=? WHERE claim_id=?`, original, id); err != nil {
				t.Fatal(err)
			}
			if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); err != nil {
				t.Fatalf("repair: %v", err)
			}
		})
	}
}
