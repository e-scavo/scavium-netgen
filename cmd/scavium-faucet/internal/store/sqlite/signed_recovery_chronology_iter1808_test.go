package sqlite

import (
	"context"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// The bounded recovery snapshot must choose the oldest durable signed attempt
// by actual instant and nanosecond, not by SQLite's rounded julianday().
func TestSignedRecovery1808NanosecondBoundedOrdering(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	// Simulate a legacy/corrupt DB with multiple unresolved attempts. The
	// production UNIQUE index correctly prevents this state; this read-only
	// recovery test must not weaken that production invariant.
	if _, err := s.db.ExecContext(ctx, `DROP INDEX idx_signed_attempts_single_unresolved`); err != nil {
		t.Fatal(err)
	}
	for i, tc := range []struct{ id, stamp string }{
		{"signed1808_z", "2026-11-22T10:00:00.000000003Z"},
		{"signed1808_a", "2026-11-22T10:00:00.000000001Z"},
		{"signed1808_b", "2026-11-22T11:00:00.000000002+01:00"},
	} {
		if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?, '1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, tc.id, common.HexToAddress("0x1234").Hex()); err != nil {
			t.Fatal(err)
		}
		hash, signed, signer := signedFixture93(t, uint64(100+i))
		// A real preparation intentionally rejects a second unresolved payout.
		// This diagnostic fixture inserts independent durable evidence directly,
		// simulating legacy/multiprocess recovery without bypassing production gates.
		if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts
			(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at)
			VALUES (?,?,?,?,?,31337,?)`, tc.id, hash.Hex(), signed, int64(100+i), signer.Hex(), tc.stamp); err != nil {
			t.Fatal(err)
		}
		if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET prepared_at=? WHERE claim_id=?`, tc.stamp, tc.id); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.listUnresolvedSignedAttemptsLimited323(ctx, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].ClaimID != "signed1808_a" || got[1].ClaimID != "signed1808_b" {
		t.Fatalf("wrong bounded signed recovery chronology: %+v", got)
	}
}
