package sqlite

import (
	"context"
	"path/filepath"
	"testing"
)

// Iter2693: SQLite permits out-of-band type corruption despite column affinity.
// A bytewise-identical payload is not sufficient authority when the journal
// stores a metadata column in a noncanonical storage class.
func TestSignedBroadcast2693RejectsNoncanonicalStorageTypes(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "types.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	hash, raw, sender := signedFixture93(t, 24)
	const id = "storage-types-2693"
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err := s.PrepareSignedTransaction(ctx, id, hash, raw, 24, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err := s.AuthorizeSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
	// SQLite numeric affinity permits REAL representation for integral values.
	for _, col := range []string{"nonce", "chain_id"} {
		t.Run(col, func(t *testing.T) {
			if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET `+col+`=CAST(`+col+` AS REAL) WHERE claim_id=?`, id); err != nil {
				t.Fatal(err)
			}
			var storage string
			if err := s.db.QueryRowContext(ctx, `SELECT typeof(`+col+`) FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&storage); err != nil {
				t.Fatal(err)
			}
			if storage != "integer" && s.AuthorizeSignedBroadcast(ctx, id, hash) == nil {
				t.Fatalf("noncanonical %s storage authorized", storage)
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET `+col+`=CAST(`+col+` AS INTEGER) WHERE claim_id=?`, id); err != nil {
				t.Fatal(err)
			}
		})
	}
	// A blob address can contain the same visible bytes, but must not authorize.
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET sender_address=CAST(sender_address AS BLOB) WHERE claim_id=?`, id); err != nil {
		t.Fatal(err)
	}
	if err := s.AuthorizeSignedBroadcast(ctx, id, hash); err == nil {
		t.Fatal("BLOB sender identity authorized")
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET sender_address=CAST(sender_address AS TEXT) WHERE claim_id=?`, id); err != nil {
		t.Fatal(err)
	}
	if err := s.AuthorizeSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatalf("restored journal rejected: %v", err)
	}
}
