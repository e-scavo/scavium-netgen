package worker

import (
	"context"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Impl26/3115: two snapshots with one durable ID but different campaign or
// invitation provenance are not proof of a releasable unsent lease.
func TestWorker3115MalformedReservationConflictingProvenanceProtected(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func(*domain.Claim)
	}{
		{"campaign", func(c *domain.Claim) { c.CampaignID = "other-campaign" }},
		{"invitation", func(c *domain.Claim) { c.InvitationCode = "other-invitation" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			first := fakeClaim("same-durable-id")
			first.CampaignID = "campaign-A"
			first.InvitationCode = "invite-A"
			second := first
			tc.mutate(&second)
			for _, claims := range [][]domain.Claim{{first, second}, {second, first}} {
				protected := signedReservationIDs2638(claims)
				if _, ok := protected[first.ID]; !ok {
					t.Fatalf("conflicting provenance not protected: %+v", claims)
				}
			}
		})
	}
}

// Impl26/3116: exercise the real malformed-dequeue cleanup, not just the
// protection helper. A conflicting provenance must not release that durable
// ID; an unrelated, well-formed unsent reservation may still be cleaned up.
func TestWorker3116MalformedReservationPreservesConflictingID(t *testing.T) {
	first := fakeClaim("conflicting-3116")
	first.CampaignID = "campaign-one"
	second := first
	second.CampaignID = "campaign-two"
	unrelated := fakeClaim("unrelated-3116")
	for _, claims := range [][]domain.Claim{{first, second, unrelated}, {second, first, unrelated}} {
		q := &signedMalformedQueue2636{claimsReturned: claims}
		sender := &fakeSender{}
		err := New(q, sender, DefaultConfig(), nil).processBatch(context.Background())
		if err == nil {
			t.Fatal("malformed reservation accepted")
		}
		if sender.calls != 0 || len(q.acked) != 0 {
			t.Fatalf("unsafe send/ACK: %d %v", sender.calls, q.acked)
		}
		if len(q.released) != 1 || q.released[0] != unrelated.ID {
			t.Fatalf("unsafe cleanup: released=%v", q.released)
		}
	}
}
