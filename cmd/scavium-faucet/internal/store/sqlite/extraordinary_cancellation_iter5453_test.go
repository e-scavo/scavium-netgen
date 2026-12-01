package sqlite

import (
	"context"
	"errors"
	"testing"
)

// A canceled approval must not consume the durable nonce or partially disable
// the token/campaign, even when the signature and state are otherwise valid.
func TestExtraordinary5453CanceledContextPreservesDurableState(t *testing.T) {
	s, pub, _, approval, signature, now := setupExtraordinary5344(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := s.RevokeVerifiedTokenWithApproval5343(ctx, 31337, pub, approval, signature, now)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled approval error=%v, want context.Canceled", err)
	}
	assertNoExtraordinaryWrites5345(t, s)
	// The rejected attempt must not burn the signed authorization: the same
	// approval remains valid if a new, authorized request executes promptly.
	if err := s.RevokeVerifiedTokenWithApproval5343(context.Background(), 31337, pub, approval, signature, now); err != nil {
		t.Fatalf("valid retry after canceled attempt: %v", err)
	}
}
