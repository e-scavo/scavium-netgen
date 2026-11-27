package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"
)

// 3381: the direct fenced confirmation entrypoint must enforce the same exact
// claim identity as the RPC observation and RPC-assisted confirmation paths.
// Reject before beginning a write transaction even when the proof is invalid.
func TestRecovery3381DirectFencedRejectsPaddedClaimIdentity(t *testing.T) {
	ctx := context.Background()
	s, id := setupSendingRPC235(t)
	token, err := s.AcquireReconciliationFence(ctx, "owner-3381", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	for _, claimID := range []string{" " + id, id + " ", "\t" + id, id + "\n"} {
		err := s.ResolveConfirmedSignedAttemptFenced(ctx, claimID, 1, *token, chain.SignedAttemptInspection{})
		if err == nil || !strings.Contains(err.Error(), "invalid fenced confirmation input") {
			t.Fatalf("claim %q: %v", claimID, err)
		}
	}
	assertPendingWithoutProof320(t, s, id)
}
