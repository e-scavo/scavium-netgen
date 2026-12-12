package sqlite

import (
	"context"
	"path/filepath"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Readback must not turn a database/sql storage coercion into trusted signed
// journal evidence, including for a still-pending attempt.
func TestAck6252InspectionRejectsSignedJournalStorageDrift(t *testing.T) {
	for _, tc := range []struct {
		name    string
		pending bool
		change  string
	}{
		{"nonce_blob", false, `UPDATE signed_transaction_attempts SET nonce=CAST(nonce AS BLOB) WHERE claim_id=?`},
		{"chain_blob", true, `UPDATE signed_transaction_attempts SET chain_id=CAST(chain_id AS BLOB) WHERE claim_id=?`},
		{"sender_blob", false, `UPDATE signed_transaction_attempts SET sender_address=CAST(sender_address AS BLOB) WHERE claim_id=?`},
		{"payload_text", false, `UPDATE signed_transaction_attempts SET signed_tx=CAST(signed_tx AS TEXT) WHERE claim_id=?`},
		{"prepared_blob", false, `UPDATE signed_transaction_attempts SET prepared_at=CAST(prepared_at AS BLOB) WHERE claim_id=?`},
		{"prepared_future", true, `UPDATE signed_transaction_attempts SET prepared_at='2999-01-01T00:00:00Z' WHERE claim_id=?`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			s, err := Open(filepath.Join(t.TempDir(), "drift.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			hash, raw, sender := signedFixture93(t, 94)
			id := "ack6252-storage"
			if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
				t.Fatal(err)
			}
			if err = s.PrepareSignedTransaction(ctx, id, hash, raw, 94, sender, 31337); err != nil {
				t.Fatal(err)
			}
			if !tc.pending {
				if err = s.Ack(ctx, id, domain.Transaction{Hash: hash}); err != nil {
					t.Fatal(err)
				}
			}
			if ok, e := s.InspectDurableAck2749(ctx, id, hash); e != nil || ok != !tc.pending {
				t.Fatalf("baseline unexpected: %v %v", ok, e)
			}
			if _, err = s.db.ExecContext(ctx, tc.change, id); err != nil {
				t.Fatal(err)
			}
			if ok, e := s.InspectDurableAck2749(ctx, id, hash); e == nil || ok {
				t.Fatalf("malformed journal %s accepted: %v %v", tc.name, ok, e)
			}
		})
	}
}
