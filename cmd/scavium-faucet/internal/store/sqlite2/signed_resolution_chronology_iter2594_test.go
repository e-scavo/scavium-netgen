package sqlite

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
)

// Iter2594: recovery chronology is protected by SQLite even when a writer
// bypasses the Go API, including after reopening the database.
func TestSignedResolution2594ChronologyAcrossReopen(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "chronology.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at,signed_payout_reservation_version) VALUES('v2594','0x1234567890123456789012345678901234567890','1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',1),('old2594','0x1234567890123456789012345678901234567890','1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',0)`)
	if err != nil {
		t.Fatal(err)
	}
	for _, claim := range []string{"v2594"} {
		_, err = s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES(?,?,x'0102',?,'0x1234567890123456789012345678901234567890',1,'2026-01-02T00:00:00Z')`, claim, "hash"+claim, len(claim))
		if err != nil {
			t.Fatal(err)
		}
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	_, err = s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at='2026-01-01T23:59:59Z' WHERE claim_id='v2594'`)
	if err == nil || !strings.Contains(err.Error(), "resolution precedes preparation") {
		t.Fatalf("retroactive resolution: %v", err)
	}
	var pending int
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id='v2594' AND resolved_at IS NULL`).Scan(&pending); err != nil || pending != 1 {
		t.Fatalf("pending=%d err=%v", pending, err)
	}
	// Version zero is intentionally left to historical repair rules.
	_, err = s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES('old2594','hashold2594',x'0102',100,'0x1234567890123456789012345678901234567890',1,'2026-01-02T00:00:00Z','2026-01-01T23:59:59Z')`)
	if err != nil {
		t.Fatalf("legacy compatibility: %v", err)
	}
	_, err = s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at='2026-01-02T00:00:01Z' WHERE claim_id='v2594'`)
	if err != nil {
		t.Fatalf("valid resolution: %v", err)
	}
}

// Iter2595: raw SQL cannot persist an unidentifiable signed attempt and
// thereby create an unrecoverable but unresolved payout.
func TestSignedInsert2595IdentityShape(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "identity.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	_, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at,signed_payout_reservation_version) VALUES('v2595','0x1234567890123456789012345678901234567890','1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',1)`)
	if err != nil {
		t.Fatal(err)
	}
	query := `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES('v2595',?,?,?,?,?,'2026-01-02T00:00:00Z')`
	for i, tc := range []struct {
		hash   string
		signed any
		nonce  int
		sender string
		chain  int
	}{
		{"hash", []byte{}, 1, "sender", 1},
		{"hash", []byte{1}, -1, "sender", 1},
		{"hash", []byte{1}, 1, "sender", 0},
		{"", []byte{1}, 1, "sender", 1},
		{"hash", []byte{1}, 1, "", 1},
	} {
		_, err = s.db.ExecContext(ctx, query, tc.hash, tc.signed, tc.nonce, tc.sender, tc.chain)
		if err == nil || !strings.Contains(err.Error(), "nonempty typed identity") {
			t.Fatalf("case %d: %v", i, err)
		}
	}
	var count int
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id='v2595'`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("invalid persisted count=%d err=%v", count, err)
	}
	_, err = s.db.ExecContext(ctx, query, "hash2595", []byte{1, 2}, 1, "sender", 1)
	if err != nil {
		t.Fatalf("valid insert: %v", err)
	}
}
