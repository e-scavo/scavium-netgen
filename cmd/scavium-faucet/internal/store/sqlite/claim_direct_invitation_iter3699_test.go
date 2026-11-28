package sqlite

import (
	"context"
	"math/big"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
)

func TestClaim3699DirectWriterRejectsNoncanonicalInvitation(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, code := range []string{" invite-1 ", "invite-1 ", " invite-1"} {
		c := testClaim("direct-3699-invalid")
		c.TokenID = "native"
		c.InvitationCode = code
		c.AmountWei = big.NewInt(4)
		c.Status = domain.ClaimStatusQueued
		if _, err := s.CreateClaimWithIdempotency(ctx, c, "direct-3699-invalid-key"); err == nil {
			t.Fatalf("accepted invitation %q", code)
		}
		if _, err := s.GetClaim(ctx, c.ID); err == nil {
			t.Fatalf("persisted invalid invitation %q", code)
		}
	}
	original := testClaim("direct-3699-original")
	original.TokenID = "native"
	original.InvitationCode = "invite-1"
	original.AmountWei = big.NewInt(4)
	original.Status = domain.ClaimStatusQueued
	if _, err := s.CreateClaimWithIdempotency(ctx, original, "direct-3699-replay-key"); err != nil {
		t.Fatal(err)
	}
	replay := original
	replay.ID = "direct-3699-replay"
	replay.InvitationCode = " invite-1 "
	if _, err := s.CreateClaimWithIdempotency(ctx, replay, "direct-3699-replay-key"); err == nil {
		t.Fatal("accepted padded invitation replay")
	}
	stored, err := s.GetClaim(ctx, original.ID)
	if err != nil || stored.InvitationCode != "invite-1" {
		t.Fatalf("original=%+v err=%v", stored, err)
	}
}
