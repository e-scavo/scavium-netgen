package sqlite

import (
	"context"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestFailRejectsResolvedSignedHistoryIter103(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	claim := testClaim("signed_history_fail_103")
	claim.Status = domain.ClaimStatusSending
	if _, err := s.CreateClaim(ctx, claim); err != nil {
		t.Fatal(err)
	}
	hash, signed, sender := signedFixture93(t, 103)
	if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES (?,?,?,?,?,31337,'2026-01-01T00:00:00Z',NULL)`, claim.ID, hash.Hex(), signed, 103, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	for _, maxRetries := range []int{1, 3} {
		if err := s.Fail(ctx, claim.ID, "ambiguous error", maxRetries); err == nil {
			t.Fatalf("maxRetries=%d accepted signed history", maxRetries)
		}
		stored, err := s.GetClaim(ctx, claim.ID)
		if err != nil {
			t.Fatal(err)
		}
		if stored.Status != domain.ClaimStatusSending || stored.RetryCount != 0 {
			t.Fatalf("mutated signed claim: %+v", stored)
		}
	}
}

func TestFailAllowsUnsignedSendingIter103(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	claim := testClaim("unsigned_fail_103")
	claim.Status = domain.ClaimStatusSending
	if _, err := s.CreateClaim(ctx, claim); err != nil {
		t.Fatal(err)
	}
	if err := s.Fail(ctx, claim.ID, "pre-signing failure", 1); err != nil {
		t.Fatal(err)
	}
	stored, err := s.GetClaim(ctx, claim.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Status != domain.ClaimStatusFailed || stored.RetryCount != 1 {
		t.Fatalf("unexpected unsigned claim: %+v", stored)
	}
}

func TestStuckSendingExcludesResolvedSignedHistoryIter104(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, id := range []string{"signed_stuck_104", "unsigned_stuck_104"} {
		claim := testClaim(id)
		claim.Status = domain.ClaimStatusSending
		if _, err := s.CreateClaim(ctx, claim); err != nil {
			t.Fatal(err)
		}
		if _, err := s.db.ExecContext(ctx, `UPDATE requests SET updated_at = '2025-01-01T00:00:00Z' WHERE id = ?`, id); err != nil {
			t.Fatal(err)
		}
	}
	hash, signed, sender := signedFixture93(t, 104)
	if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES (?,?,?,?,?,31337,'2026-01-01T00:00:00Z',NULL)`, "signed_stuck_104", hash.Hex(), signed, 104, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at='2026-01-02T00:00:00Z' WHERE claim_id='signed_stuck_104'`); err != nil {
		t.Fatal(err)
	}
	// Iter1152: a reservation updated before its creation is corrupt, not
	// an eligible unsigned retry. Repair the test fixture before listing.
	if _, err := s.ListStuckSending(ctx, time.Hour, 10); err == nil {
		t.Fatal("invalid unsigned sending reservation accepted")
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET created_at='2024-01-01T00:00:00Z' WHERE id='unsigned_stuck_104'`); err != nil {
		t.Fatal(err)
	}
	claims, err := s.ListStuckSending(ctx, time.Hour, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(claims) != 1 || claims[0].ID != "unsigned_stuck_104" {
		t.Fatalf("unsafe stuck claim list: %+v", claims)
	}
}
