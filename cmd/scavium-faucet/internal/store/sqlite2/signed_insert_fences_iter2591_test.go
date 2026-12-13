package sqlite

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
)

// Iter2591-2592: verify that raw SQL and independent SQLite openings cannot
// create versioned evidence that evades the durable unresolved inventory.
func TestSignedInsert2591And2592AcrossReopen(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "journal.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at,signed_payout_reservation_version) VALUES('v2591','0x1234567890123456789012345678901234567890','1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',1),('legacy2591','0x1234567890123456789012345678901234567890','1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',0)`)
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
	insert := `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES(?,?,x'0102',?,'0x1234567890123456789012345678901234567890',1,?,?)`
	for i, tc := range []struct {
		prepared any
		resolved any
		reason   string
	}{
		{"2026-01-01T00:00:00Z", "2026-01-02T00:00:00Z", "must be inserted unresolved"},
		{"", nil, "requires preparation timestamp"},
		{"  ", nil, "requires preparation timestamp"},
		{"not-a-time", nil, "requires preparation timestamp"},
		{" 2026-01-01T00:00:00Z", nil, "requires preparation timestamp"},
		{[]byte("2026-01-01T00:00:00Z"), nil, "requires preparation timestamp"},
	} {
		_, err = s.db.ExecContext(ctx, insert, "v2591", "hashbad"+string(rune('a'+i)), i+1, tc.prepared, tc.resolved)
		if err == nil || !strings.Contains(err.Error(), tc.reason) {
			t.Fatalf("case %d: %v", i, err)
		}
	}
	var count int
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id='v2591'`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("rejected rows count=%d err=%v", count, err)
	}
	// Historical version-0 rows preserve their existing direct-SQL repair path.
	_, err = s.db.ExecContext(ctx, insert, "legacy2591", "hashlegacy2591", 100, "2026-01-01T00:00:00Z", "2026-01-02T00:00:00Z")
	if err != nil {
		t.Fatalf("legacy compatibility: %v", err)
	}
	_, err = s.db.ExecContext(ctx, insert, "v2591", "hashgood2591", 101, "2026-01-01T00:00:00Z", nil)
	if err != nil {
		t.Fatalf("valid unresolved versioned journal: %v", err)
	}
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id='v2591' AND resolved_at IS NULL`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("unresolved count=%d err=%v", count, err)
	}
}

func TestSignedResolution2593RejectsMalformedNonemptyTimestamp(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "resolution.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	_, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at,signed_payout_reservation_version) VALUES('v2593','0x1234567890123456789012345678901234567890','1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',1)`)
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES('v2593','hash2593',x'0102',1,'0x1234567890123456789012345678901234567890',1,'2026-01-01T00:00:00Z')`)
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"not-a-time", "2026-01-02T00:00:00Z ", " 2026-01-02T00:00:00Z"} {
		_, err = s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at=? WHERE claim_id='v2593'`, bad)
		if err == nil || !strings.Contains(err.Error(), "requires parseable timestamp") {
			t.Fatalf("bad=%q err=%v", bad, err)
		}
	}
	var unresolved int
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id='v2593' AND resolved_at IS NULL`).Scan(&unresolved); err != nil || unresolved != 1 {
		t.Fatalf("unresolved=%d err=%v", unresolved, err)
	}
	_, err = s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at='2026-01-02T00:00:00Z' WHERE claim_id='v2593'`)
	if err != nil {
		t.Fatalf("valid resolution: %v", err)
	}
}
