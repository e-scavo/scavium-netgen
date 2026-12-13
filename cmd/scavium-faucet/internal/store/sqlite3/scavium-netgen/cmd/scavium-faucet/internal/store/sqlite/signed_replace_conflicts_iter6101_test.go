package sqlite

import (
	"context"
	"path/filepath"
	"testing"
)

func TestSigned6101ConflictingTxHashCannotDisplaceAnotherClaim(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "hash.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for _, id := range []string{"protected6101", "legacy6101"} {
		version := 0
		if id == "protected6101" {
			version = 1
		}
		if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at,signed_payout_reservation_version) VALUES(?,?, '99','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',?)`, id, "0x1234567890123456789012345678901234567890", version); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES('protected6101','0xprotected6101',x'0102',1,'0x1234567890123456789012345678901234567890',1,'2026-01-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT OR REPLACE INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES('legacy6101','0xprotected6101',x'0304',2,'0x1234567890123456789012345678901234567890',1,'2026-01-01T00:00:00Z')`); err == nil {
		t.Fatal("tx_hash UNIQUE conflict displaced versioned claim journal")
	}
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id='protected6101' AND tx_hash='0xprotected6101'`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("versioned journal displaced n=%d err=%v", n, err)
	}
	// The globally unique unresolved slot remains held by the protected attempt;
	// ACK it before inserting the independent legacy journal.
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at='2026-01-03T00:00:00Z' WHERE claim_id='protected6101'`); err != nil {
		t.Fatal(err)
	}
	// Maintain version-0 historical repair contract for a legacy journal.
	if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES('legacy6101','0xlegacy6101',x'0102',1,'0x1234567890123456789012345678901234567890',1,'2026-01-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT OR REPLACE INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES('legacy6101','0xlegacy6101new',x'0102',1,'0x1234567890123456789012345678901234567890',1,'2026-01-01T00:00:00Z')`); err != nil {
		t.Fatalf("legacy journal repair regressed: %v", err)
	}
}

func TestSigned6102IdempotencyCollisionCannotDisplaceVersionedClaim(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "idempotency.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at,signed_payout_reservation_version,idempotency_key) VALUES('protected6102','0x1234567890123456789012345678901234567890','99','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',1,'key6102')`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES('protected6102','0xprotected6102',x'0102',1,'0x1234567890123456789012345678901234567890',1,'2026-01-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT OR REPLACE INTO requests(id,address,amount_wei,status,created_at,updated_at,signed_payout_reservation_version,idempotency_key) VALUES('forged6102','0x0000000000000000000000000000000000000001','1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',0,'key6102')`); err == nil {
		t.Fatal("idempotency collision displaced journaled versioned claim")
	}
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM requests WHERE id='protected6102' AND idempotency_key='key6102'`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("versioned parent overwritten count=%d err=%v", n, err)
	}
}

// UPDATE OR REPLACE is an independent collision path: no BEFORE INSERT fires.
// A legacy journal's mutable tx_hash must not delete a versioned signed record.
func TestSigned6103UpdateOrReplaceCannotDisplaceVersionedTxHash(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "update-replace.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for _, rec := range []struct {
		id      string
		version int
	}{{"v6103", 1}, {"legacy6103", 0}} {
		if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at,signed_payout_reservation_version) VALUES(?, '0x1234567890123456789012345678901234567890','99','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',?)`, rec.id, rec.version); err != nil {
			t.Fatal(err)
		}
	}
	for _, rec := range []struct{ id, hash string }{{"v6103", "0x6103protected"}, {"legacy6103", "0x6103legacy"}} {
		if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES(?,?,x'0102',1,'0x1234567890123456789012345678901234567890',1,'2026-01-01T00:00:00Z')`, rec.id, rec.hash); err != nil {
			t.Fatal(err)
		}
		if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at='2026-01-03T00:00:00Z' WHERE claim_id=?`, rec.id); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.db.ExecContext(ctx, `PRAGMA recursive_triggers=OFF`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE OR REPLACE signed_transaction_attempts SET tx_hash='0x6103protected' WHERE claim_id='legacy6103'`); err == nil {
		t.Fatal("UPDATE OR REPLACE stole protected signed journal hash")
	}
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id='v6103' AND tx_hash='0x6103protected'`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("versioned journal replaced: n=%d err=%v", n, err)
	}
}

func TestSigned6104UpdateOrReplaceCannotStealJournaledClaimKey(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "req-update-replace.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for _, rec := range []struct {
		id, key string
		version int
	}{{"protected6104", "reserved6104", 1}, {"legacy6104", "legacykey6104", 0}} {
		if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at,signed_payout_reservation_version,idempotency_key) VALUES(?, '0x1234567890123456789012345678901234567890','99','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',?,?)`, rec.id, rec.version, rec.key); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES('protected6104','0x6104',x'0102',1,'0x1234567890123456789012345678901234567890',1,'2026-01-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `PRAGMA recursive_triggers=OFF`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE OR REPLACE requests SET idempotency_key='reserved6104' WHERE id='legacy6104'`); err == nil {
		t.Fatal("UPDATE OR REPLACE stole journaled claim idempotency key")
	}
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM requests WHERE id='protected6104' AND idempotency_key='reserved6104'`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("versioned claim displaced n=%d err=%v", n, err)
	}
}

func TestSigned6105JournaledClaimIdentityCannotMove(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "req-move.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at,signed_payout_reservation_version,idempotency_key) VALUES('protected6105','0x1234567890123456789012345678901234567890','99','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',1,'key6105')`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES('protected6105','0x6105',x'0102',1,'0x1234567890123456789012345678901234567890',1,'2026-01-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET id='moved6105' WHERE id='protected6105'`); err == nil {
		t.Fatal("direct UPDATE moved journaled claim primary identity")
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET idempotency_key='changed6105' WHERE id='protected6105'`); err == nil {
		t.Fatal("direct UPDATE changed journaled claim idempotency key")
	}
}
