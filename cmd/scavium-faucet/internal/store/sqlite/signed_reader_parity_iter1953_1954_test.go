package sqlite

import (
	"context"
	"testing"
	"time"
)

// Iter1953-1954: a direct operator lookup, unresolved inventory, and watcher
// validation must all hydrate the same durable preparation timestamp before
// cryptographic validation. Keep this test independent of the historical
// corruption fixtures to prevent a future silent omission of prepared_at.
func TestSignedReader1953PreparedChronologyParity(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	_, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES ('reader1953','0x1234','1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`)
	if err != nil {
		t.Fatal(err)
	}
	hash, signed, sender := signedFixture93(t, 7)
	if err := s.PrepareSignedTransaction(ctx, "reader1953", hash, signed, 7, sender, 31337); err != nil {
		t.Fatal(err)
	}
	rows, err := s.ListUnresolvedSignedAttempts(ctx)
	if err != nil || len(rows) != 1 || rows[0].PreparedAt.Before(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("inventory: %+v %v", rows, err)
	}
	got, raw, err := s.SignedTransactionAttempt(ctx, "reader1953")
	if err != nil || got != hash || len(raw) != len(signed) {
		t.Fatalf("lookup: %s %d %v", got, len(raw), err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET prepared_at='1999-12-31T23:59:59Z' WHERE claim_id='reader1953'`); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.SignedTransactionAttempt(ctx, "reader1953"); err == nil {
		t.Fatal("pre-EVM journal chronology accepted by direct lookup")
	}
}
