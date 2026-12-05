package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func reserveForGuard6488_17(t *testing.T, s *Store) domain.Claim {
	t.Helper()
	ctx := context.Background()
	c := testClaim("fresh-reservation-6488-17")
	if _, err := s.CreateClaim(ctx, c); err != nil {
		t.Fatal(err)
	}
	claims, err := s.DequeueOneForPayout(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(claims) != 1 || claims[0].ID != c.ID || claims[0].Status != domain.ClaimStatusSending {
		t.Fatalf("bad reservation: %+v", claims)
	}
	return claims[0]
}

// The old post-reservation startup reconciler always rejected its own freshly
// dequeued unsigned sending claim. The new post gate must not do that.
func TestPostReservation6488_17AllowsOnlyFreshOwnReservation(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	claim := reserveForGuard6488_17(t, s)
	if err := s.ValidatePostReservationForPayout6488_17(context.Background(), claim, "post-gate-6488-17", 30*time.Second); err != nil {
		t.Fatalf("fresh claim rejected: %v", err)
	}
	saved, err := s.GetClaim(context.Background(), claim.ID)
	if err != nil || saved.Status != domain.ClaimStatusSending {
		t.Fatalf("post gate mutated claim: %+v %v", saved, err)
	}
	// The operator/startup inspector must STILL classify the same reservation
	// as ambiguous; the exemption is scoped exclusively to the new gate.
	if err := s.inspectRecoveryPreflightInventory424(context.Background()); err == nil || !strings.Contains(err.Error(), SendingNoJournal) {
		t.Fatalf("startup safety gate was weakened: %v", err)
	}
}

func TestPostReservation6488_17RejectsForgedAndStaleSnapshots(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	claim := reserveForGuard6488_17(t, s)
	ctx := context.Background()
	old := claim
	old.UpdatedAt = old.UpdatedAt.Add(-time.Hour)
	if err := s.ValidatePostReservationForPayout6488_17(ctx, old, "old-6488-17", 30*time.Second); err == nil {
		t.Fatal("stale reservation authorized")
	}
	changed := claim
	changed.Address = domain.MustValidateAddress("0x0000000000000000000000000000000000000002")
	if err := s.ValidatePostReservationForPayout6488_17(ctx, changed, "mismatch-6488-17", 30*time.Second); err == nil {
		t.Fatal("recipient mismatch authorized")
	}
	impostor := claim
	impostor.ID = "another-claim-6488-17"
	if err := s.ValidatePostReservationForPayout6488_17(ctx, impostor, "foreign-6488-17", 30*time.Second); err == nil {
		t.Fatal("foreign claim authorized")
	}
	if err := s.ValidatePostReservationForPayout6488_17(ctx, claim, "valid-6488-17", 30*time.Second); err != nil {
		t.Fatalf("rejected valid reservation after fail-closed checks: %v", err)
	}
}

func TestPostReservation6488_17RejectsHistoricalJournalAndActiveFence(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	claim := reserveForGuard6488_17(t, s)
	existing, err := s.AcquireReconciliationFence(ctx, "other-owner-6488-17", 30*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.ValidatePostReservationForPayout6488_17(ctx, claim, "contender-6488-17", 30*time.Second); err == nil {
		t.Fatal("active fence bypassed")
	}
	if err := s.ReleaseReconciliationFence(ctx, *existing); err != nil {
		t.Fatal(err)
	}
	// Any signed history, resolved or otherwise, disqualifies a new payout.
	_, err = s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES (?,?,x'01',3,?,1987374788,?)`, claim.ID, "0x"+strings.Repeat("a", 64), "0x5FA808aD3C53c8b7554bcc033F0e10c2b039bBD4", time.Now().UTC().Format(time.RFC3339Nano))
	if err != nil {
		t.Fatal(err)
	}
	if err := s.ValidatePostReservationForPayout6488_17(ctx, claim, "history-6488-17", 30*time.Second); err == nil {
		t.Fatal("signed history bypassed")
	}
}
