package sqlite

import (
	"context"
	"database/sql"
	_ "modernc.org/sqlite"
	"path/filepath"
	"strings"
	"testing"
)

// Iter2781: SQLite dynamic types are not trusted as a valid chain identity.
func TestBroadcast2781PendingJournalNetworkRejectsWrongSQLiteType(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "chain.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,chain_id,sender_address,prepared_at) VALUES('c',? ,x'01',1,31337,'0xabc','2026-01-01T00:00:00Z')`, "0x"+strings.Repeat("a", 64)); err != nil {
		// The schema may require an existing claim; insert one and retry.
		if _, err = db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES('c','0xabc','1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`); err != nil {
			t.Fatal(err)
		}
		if _, err = db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,chain_id,sender_address,prepared_at) VALUES('c',?,x'01',1,31337,'0xabc','2026-01-01T00:00:00Z')`, "0x"+strings.Repeat("a", 64)); err != nil {
			t.Fatal(err)
		}
	}
	if err = s.VerifyUnresolvedSignedJournalNetwork2780(ctx, 31337); err != nil {
		t.Fatalf("valid network: %v", err)
	}
	if _, err = db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET chain_id=x'010203' WHERE claim_id='c'`); err != nil {
		t.Fatal(err)
	}
	if err = s.VerifyUnresolvedSignedJournalNetwork2780(ctx, 31337); err == nil {
		t.Fatal("blob chain ID accepted")
	}
}
