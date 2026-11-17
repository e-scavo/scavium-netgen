package sqlite

import (
	"context"
	"strings"
	"testing"
)

func TestPrepareSigned875RejectsNonCanonicalClaimID(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	hash, payload, sender := signedFixture93(t, 12)
	for _, id := range []string{" ", " leading", "trailing ", "\t"} {
		if err := s.PrepareSignedTransaction(ctx, id, hash, payload, 12, sender, 31337); err == nil {
			t.Fatalf("accepted noncanonical claim ID %q", id)
		}
	}
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("unexpected journal writes: %d %v", n, err)
	}
}

func TestPrepareSigned875RejectsMalformedHistoricalClaimID(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	addr := "0x0000000000000000000000000000000000001234"
	for _, id := range []string{" ", "fresh875"} {
		if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES(?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, addr); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES(' ','0x1234',x'01',1,?,31337,'2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`, addr); err != nil {
		t.Fatal(err)
	}
	hash, payload, sender := signedFixture93(t, 12)
	err := s.PrepareSignedTransaction(ctx, "fresh875", hash, payload, 12, sender, 31337)
	if err == nil || !strings.Contains(err.Error(), "malformed historical identity") {
		t.Fatalf("accepted malformed history: %v", err)
	}
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id='fresh875'`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("unexpected journal write: %d %v", n, err)
	}
}
