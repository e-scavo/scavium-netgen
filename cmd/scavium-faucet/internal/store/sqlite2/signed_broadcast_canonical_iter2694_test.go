package sqlite

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
)

// Iter2694: a case-insensitive SQL predicate must never become authority to
// broadcast an attempt whose durable journal hash is not canonical.
func TestSignedBroadcast2694RejectsCaseFoldedJournalHash(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "canonical.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	hash, raw, sender := signedFixture93(t, 25)
	const id = "canonical-hash-2694"
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err := s.PrepareSignedTransaction(ctx, id, hash, raw, 25, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err := s.AuthorizeSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
	altered := strings.ToLower(hash.Hex())
	if altered == hash.Hex() {
		altered = strings.ToUpper(hash.Hex())
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET tx_hash=? WHERE claim_id=?`, altered, id); err != nil {
		t.Fatal(err)
	}
	if err := s.AuthorizeSignedBroadcast(ctx, id, hash); err == nil {
		t.Fatal("noncanonical journal hash authorized")
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET tx_hash=? WHERE claim_id=?`, hash.Hex(), id); err != nil {
		t.Fatal(err)
	}
	if err := s.AuthorizeSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatalf("restored canonical hash rejected: %v", err)
	}
}
