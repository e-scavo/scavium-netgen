package sqlite

import (
	"context"
	"path/filepath"
	"testing"
)

// Iter2690-2692: an intact signed payload cannot authorize a mutated
// nonce, sender or chain metadata in the persistent journal.
func TestSignedBroadcast2690MetadataIdentity(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "identity.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	hash, raw, sender := signedFixture93(t, 24)
	const id = "identity-2690"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, id, hash, raw, 24, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err = s.AuthorizeSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, column string
		value        any
	}{
		{"nonce", "nonce", 25}, {"sender", "sender_address", "0x0000000000000000000000000000000000000001"}, {"chain", "chain_id", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var original any
			if err := s.db.QueryRowContext(ctx, "SELECT "+tc.column+" FROM signed_transaction_attempts WHERE claim_id=?", id).Scan(&original); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, "UPDATE signed_transaction_attempts SET "+tc.column+"=? WHERE claim_id=?", tc.value, id); err != nil {
				t.Fatal(err)
			}
			if err := s.AuthorizeSignedBroadcast(ctx, id, hash); err == nil {
				t.Fatal("mutated metadata authorized")
			}
			if _, err := s.db.ExecContext(ctx, "UPDATE signed_transaction_attempts SET "+tc.column+"=? WHERE claim_id=?", original, id); err != nil {
				t.Fatal(err)
			}
			if err := s.AuthorizeSignedBroadcast(ctx, id, hash); err != nil {
				t.Fatalf("restored identity rejected: %v", err)
			}
		})
	}
}
