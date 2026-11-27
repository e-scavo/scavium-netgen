package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"
)

// Iter3388: malformed UTF-8 and replacement runes cannot represent durable
// opaque claim identities. Reject before any RPC, transaction or ACK.
func TestRecovery3388MalformedUTF8ClaimFailsClosed(t *testing.T) {
	ctx := context.Background()
	s, id := setupSendingRPC235(t)
	token, err := s.AcquireReconciliationFence(ctx, "owner-3388", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	invalid := []string{id + string([]byte{0xff}), id + string([]byte{0xc3, 0x28}), id + "\ufffd", string([]byte{0xfe}) + id}
	for _, bad := range invalid {
		if validReconciliationClaimIdentity3386(bad) {
			t.Fatalf("accepted invalid identity %q", bad)
		}
		if _, err := s.InspectAndRecordSendingObservation(ctx, nil, bad, 3, *token); err == nil || !strings.Contains(err.Error(), "invalid fenced observation input") {
			t.Fatalf("observation %q: %v", bad, err)
		}
		if err := s.ResolveConfirmedSignedAttemptFenced(ctx, bad, 1, *token, chain.SignedAttemptInspection{}); err == nil || !strings.Contains(err.Error(), "invalid fenced confirmation input") {
			t.Fatalf("ACK %q: %v", bad, err)
		}
	}
	assertPendingWithoutProof320(t, s, id)
}
