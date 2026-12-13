package sqlite

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
)

// The signed transaction and its owner must remain stable across independent
// connections and restarts. Only the resolution marker is mutable by ACK.
func TestSignedJournal2586IdentityAnd2587DeleteFence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "journal.db")
	first, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	_, err = first.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at,signed_payout_reservation_version) VALUES('v2586','0x1234567890123456789012345678901234567890','99','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',1)`)
	if err != nil {
		t.Fatal(err)
	}
	_, err = first.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES('v2586','0x1234',x'0102',1,'0x1234567890123456789012345678901234567890',1,'2026-01-01T00:00:00Z')`)
	if err != nil {
		t.Fatal(err)
	}
	if err = first.Close(); err != nil {
		t.Fatal(err)
	}
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	for _, tc := range []struct{ col, value string }{
		{"claim_id", "other"}, {"tx_hash", "0xabcd"}, {"signed_tx", "tampered"}, {"nonce", "2"},
		{"sender_address", "0x0000000000000000000000000000000000000001"}, {"chain_id", "2"}, {"prepared_at", "2026-01-02T00:00:00Z"},
	} {
		_, err := second.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET `+tc.col+`=? WHERE claim_id='v2586'`, tc.value)
		if err == nil || !strings.Contains(err.Error(), "signed journal identity is immutable") {
			t.Fatalf("%s: %v", tc.col, err)
		}
	}
	if _, err = second.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET tx_hash='0x1234' WHERE claim_id='v2586'`); err != nil {
		t.Fatalf("idempotent update: %v", err)
	}
	if _, err = second.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at='2026-01-03T00:00:00Z' WHERE claim_id='v2586'`); err != nil {
		t.Fatalf("ACK resolution: %v", err)
	}
	if _, err = second.db.ExecContext(ctx, `DELETE FROM signed_transaction_attempts WHERE claim_id='v2586'`); err == nil || !strings.Contains(err.Error(), "versioned signed journal cannot be deleted") {
		t.Fatalf("journal deletion: %v", err)
	}
	if _, err = second.db.ExecContext(ctx, `DELETE FROM requests WHERE id='v2586'`); err == nil || !strings.Contains(err.Error(), "versioned claim with signed journal cannot be deleted") {
		t.Fatalf("claim deletion: %v", err)
	}
	var n int
	if err = second.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id='v2586' AND tx_hash='0x1234' AND resolved_at IS NOT NULL`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("journal continuity %d: %v", n, err)
	}
}
