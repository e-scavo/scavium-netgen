package sqlite

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
)

func TestSignedResolution2589MonotonicAcrossRestart(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "resolution.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at,signed_payout_reservation_version) VALUES('r2589','0x1234567890123456789012345678901234567890','1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',1)`)
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES('r2589','0x1234',x'0102',1,'0x1234567890123456789012345678901234567890',1,'2026-01-01T00:00:00Z')`)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	const stamp = "2026-01-02T00:00:00Z"
	if _, err = s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at=? WHERE claim_id='r2589'`, stamp); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at=? WHERE claim_id='r2589'`, stamp); err != nil {
		t.Fatalf("idempotent: %v", err)
	}
	for _, value := range []any{nil, "2026-01-03T00:00:00Z", ""} {
		_, err = s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at=? WHERE claim_id='r2589'`, value)
		if err == nil || !(strings.Contains(err.Error(), "versioned signed journal resolution is immutable") || strings.Contains(err.Error(), "versioned signed journal resolution must be nonempty text")) {
			t.Fatalf("rewrite %v: %v", value, err)
		}
	}
	var stored string
	if err = s.db.QueryRowContext(ctx, `SELECT resolved_at FROM signed_transaction_attempts WHERE claim_id='r2589'`).Scan(&stored); err != nil || stored != stamp {
		t.Fatalf("stored=%q err=%v", stored, err)
	}
}

// A bogus resolved marker cannot remove an unresolved versioned attempt
// from recovery inventory, including when written from raw SQL.
func TestSignedResolution2590RejectsEmptyMarker(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "empty.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	_, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at,signed_payout_reservation_version) VALUES('r2590','0x1234567890123456789012345678901234567890','1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',1)`)
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES('r2590','0x1234',x'0102',1,'0x1234567890123456789012345678901234567890',1,'2026-01-01T00:00:00Z')`)
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range []any{"", "  ", []byte("2026-01-02T00:00:00Z")} {
		_, err = s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at=? WHERE claim_id='r2590'`, v)
		if err == nil || !strings.Contains(err.Error(), "versioned signed journal resolution must be nonempty text") {
			t.Fatalf("marker %v: %v", v, err)
		}
	}
	var n int
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id='r2590' AND resolved_at IS NULL`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("unresolved=%d err=%v", n, err)
	}
}
