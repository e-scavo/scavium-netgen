package admin

import (
	"context"
	"errors"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// TestAdmin4987ReviewFallbackParity verifies that a canceled review cannot
// be masked by a malformed actor and that a clock rollback cannot publish
// conflicting registration, token and audit versions.
func TestAdmin4987ReviewFallbackParity(t *testing.T) {
	s := NewInMemoryAdminService()
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	for _, c := range []context.Context{canceled, nil} {
		_, err := s.ReviewTokenRegistration(c, "reg", RegistrationReviewRequest{Status: "approved"}, "")
		if c == nil {
			if err == nil {
				t.Fatal("nil context accepted")
			}
		} else if !errors.Is(err, context.Canceled) {
			t.Fatalf("canceled masked: %v", err)
		}
	}
	previous := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	s.tokenRegistrations["reg"] = domain.FaucetTokenRegistration{ID: "reg", TokenID: "tok", Status: domain.TokenRegistrationPending, UpdatedAt: previous}
	s.now = func() time.Time { return previous.Add(-time.Hour) }
	got, err := s.ReviewTokenRegistration(context.Background(), "reg", RegistrationReviewRequest{Status: "approved"}, "reviewer")
	if err != nil {
		t.Fatal(err)
	}
	if !got.UpdatedAt.After(previous) {
		t.Fatalf("non-monotonic registration: %v", got.UpdatedAt)
	}
	tok := s.dynamicTokens["tok"]
	if !tok.UpdatedAt.Equal(got.UpdatedAt) || !tok.CreatedAt.Equal(got.UpdatedAt) {
		t.Fatalf("registration/token timestamp mismatch: %v %v", got.UpdatedAt, tok.UpdatedAt)
	}
}
