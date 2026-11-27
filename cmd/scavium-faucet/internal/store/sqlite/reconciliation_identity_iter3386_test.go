package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"
)

func TestRecovery3386InvisibleClaimIdentityFailsClosed(t *testing.T) {
	ctx := context.Background()
	s, id := setupSendingRPC235(t)
	token, err := s.AcquireReconciliationFence(ctx, "owner-3386", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{id + "\tinside", id + "\ninside", id + "\x00", id + "\u200b", id + "\u00a0", id + "\u202e"} {
		if validReconciliationClaimIdentity3386(bad) {
			t.Fatalf("accepted invisible claim %q", bad)
		}
		if _, err := s.InspectAndRecordSendingObservation(ctx, nil, bad, 3, *token); err == nil || !strings.Contains(err.Error(), "invalid fenced observation input") {
			t.Fatalf("observation %q: %v", bad, err)
		}
		if err := s.ResolveConfirmedSignedAttemptFenced(ctx, bad, 1, *token, chain.SignedAttemptInspection{}); err == nil || !strings.Contains(err.Error(), "invalid fenced confirmation input") {
			t.Fatalf("confirmation %q: %v", bad, err)
		}
	}
	if !validReconciliationClaimIdentity3386(id) {
		t.Fatalf("valid claim rejected: %q", id)
	}
	assertPendingWithoutProof320(t, s, id)
}
