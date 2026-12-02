package sqlite

import (
	"context"
	"crypto/ed25519"
	"errors"
	"scavium-netgen/cmd/scavium-faucet/internal/revocationauthority"
	"testing"
)

// A storage schema/query failure is not a business state conflict; an operator
// must not treat a 503-class database outage as a definitively stale approval.
func TestExtraordinary5476BrokenTokenReadIsNotConflict(t *testing.T) {
	s, pub, _, approval, signature, at := setupExtraordinary5344(t)
	if _, err := s.db.ExecContext(context.Background(), `DROP TABLE faucet_tokens`); err != nil {
		t.Fatal(err)
	}
	err := s.RevokeVerifiedTokenWithApproval5343(context.Background(), 31337, pub, approval, signature, at)
	if err == nil || errors.Is(err, ErrExtraordinaryRevocationConflict) {
		t.Fatalf("unavailable token storage incorrectly reported as state conflict: %v", err)
	}
}

func TestExtraordinary5476MissingTokenIsStillConflict(t *testing.T) {
	s, pub, priv, approval, _, at := setupExtraordinary5344(t)
	approval.TokenID = "missing-token-5476"
	digest, err := revocationauthority.Digest(approval)
	if err != nil {
		t.Fatal(err)
	}
	signature := ed25519.Sign(priv, digest[:])
	err = s.RevokeVerifiedTokenWithApproval5343(context.Background(), 31337, pub, approval, signature, at)
	if !errors.Is(err, ErrExtraordinaryRevocationConflict) {
		t.Fatalf("missing token must retain conflict semantics: %v", err)
	}
}
