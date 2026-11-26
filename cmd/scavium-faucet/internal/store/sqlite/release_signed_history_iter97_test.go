package sqlite

import (
	"context"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A resolved journal row still proves a transaction was prepared; it must
// never authorize returning a sending claim to the payout queue.
func TestReleaseUnsentRejectsResolvedSignedHistoryIter97(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id := "release_signed_history_97"
	claim := testClaim(id)
	claim.Status = domain.ClaimStatusSending
	if _, err := s.CreateClaim(ctx, claim); err != nil {
		t.Fatal(err)
	}
	hash, signed, sender := signedFixture93(t, 17)
	_, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES (?,?,?,?,?,31337,'2026-01-01T00:00:00Z',NULL)`, id, hash.Hex(), signed, 17, sender.Hex())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at='2026-01-02T00:00:00Z' WHERE claim_id=?`, id); err != nil {
		t.Fatal(err)
	}
	if err := s.ReleaseUnsentClaim(ctx, id); err == nil {
		t.Fatal("resolved signed history allowed requeue")
	}
	stored, err := s.GetClaim(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Status != domain.ClaimStatusSending {
		t.Fatalf("status changed to %s", stored.Status)
	}
	// A different claim with no signed history may still be released.
	other := testClaim("release_no_history_97")
	other.Status = domain.ClaimStatusSending
	if _, err := s.CreateClaim(ctx, other); err != nil {
		t.Fatal(err)
	}
	if err := s.ReleaseUnsentClaim(ctx, other.ID); err != nil {
		t.Fatalf("safe release: %v", err)
	}
	safe, err := s.GetClaim(ctx, other.ID)
	if err != nil || safe.Status != domain.ClaimStatusQueued {
		t.Fatalf("safe release state: %v %v", safe.Status, err)
	}
}
