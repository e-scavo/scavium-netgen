package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"
)

// Iter2043: a terminal receipt must reject a noncanonical resolved journal
// timestamp without committing the sent -> confirmed transition.
func TestTerminalSignedChronologyIter2043(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id := "terminal-signed-chronology-2043"
	makeSentClaim624(t, s, id)
	hash, payload, sender := signedFixture93(t, 7)
	if _, err := s.db.ExecContext(ctx, `UPDATE transactions SET tx_hash=? WHERE request_id=?`, hash.Hex(), id); err != nil {
		t.Fatal(err)
	}
	prepared := formatTime(time.Now().UTC().Add(-2 * time.Minute))
	resolved := formatTime(time.Now().UTC().Add(-time.Minute))
	if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES(?,?,?,?,?,?,?,?)`, id, hash.Hex(), payload, 7, sender.Hex(), 31337, prepared, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at=? WHERE claim_id=?`, resolved, id); err != nil {
		t.Fatal(err)
	}
	if err := s.ConfirmTransaction(ctx, id, 1, 21000); err != nil {
		t.Fatalf("valid journal rejected: %v", err)
	}
}

func TestTerminalSignedChronologyRejectsOffsetIter2043(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id := "terminal-signed-offset-2043"
	makeSentClaim624(t, s, id)
	hash, payload, sender := signedFixture93(t, 7)
	if _, err := s.db.ExecContext(ctx, `UPDATE transactions SET tx_hash=? WHERE request_id=?`, hash.Hex(), id); err != nil {
		t.Fatal(err)
	}
	prepared := formatTime(time.Now().UTC().Add(-2 * time.Minute))
	resolved := time.Now().UTC().Add(-time.Minute).In(time.FixedZone("offset", 3600)).Format(time.RFC3339Nano)
	if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES(?,?,?,?,?,?,?,?)`, id, hash.Hex(), payload, 7, sender.Hex(), 31337, prepared, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at=? WHERE claim_id=?`, resolved, id); err != nil {
		t.Fatal(err)
	}
	err := s.ConfirmTransaction(ctx, id, 1, 21000)
	if err == nil || !strings.Contains(err.Error(), "chronology") {
		t.Fatalf("noncanonical journal accepted: %v", err)
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "sent" {
		t.Fatalf("state mutated: %s", status)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at=? WHERE claim_id=?`, formatTime(time.Now().UTC().Add(-time.Minute)), id); err == nil {
		t.Fatal("noncanonical resolved journal was mutable")
	}
	// The immutable history requires manual review, not in-place repair.

}
