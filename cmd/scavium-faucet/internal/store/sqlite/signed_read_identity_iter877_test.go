package sqlite

import (
	"context"
	"strings"
	"testing"
)

// Corrupted journal identity must never be returned as usable recovery evidence.
func TestSignedRead877RejectsNonCanonicalHistoricalClaim(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	hash, payload, sender := signedFixture93(t, 12)
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES(' bad877 ',?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES(?,?,?,?,?,31337,'2026-01-01T00:00:00Z')`, " bad877 ", hash.Hex(), payload, 12, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ListUnresolvedSignedAttempts(ctx); err == nil || !strings.Contains(err.Error(), "invalid durable signed attempt") {
		t.Fatalf("accepted malformed journal identity: %v", err)
	}
	if _, _, err := s.SignedTransactionAttempt(ctx, " bad877 "); err == nil {
		t.Fatal("accepted noncanonical lookup")
	}
}
