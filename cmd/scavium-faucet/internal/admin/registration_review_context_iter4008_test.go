package admin

import (
	"context"
	"errors"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter4008: cancellation during review validation cannot publish a registration
// decision, mint a catalog entry, or append an audit record.
func TestAdmin4008ReviewRegistrationCancellationBeforeCommit(t *testing.T) {
	for _, decision := range []string{"approved", "rejected"} {
		for _, threshold := range []int32{1, 2} {
			s := NewInMemoryAdminService()
			reg := domain.FaucetTokenRegistration{ID: "reg4008", TokenID: "token4008", Status: domain.TokenRegistrationPending}
			s.tokenRegistrations[reg.ID] = reg
			before, err := s.RecentAuditLog(context.Background(), 100)
			if err != nil {
				t.Fatal(err)
			}
			ctx := &cancelOnNthErr3987{Context: context.Background(), threshold: threshold}
			_, err = s.ReviewTokenRegistration(ctx, reg.ID, RegistrationReviewRequest{Status: decision}, "admin")
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("decision=%s threshold=%d err=%v", decision, threshold, err)
			}
			if got := s.tokenRegistrations[reg.ID]; got.Status != domain.TokenRegistrationPending {
				t.Fatalf("decision changed: %+v", got)
			}
			if _, exists := s.dynamicTokens[reg.TokenID]; exists {
				t.Fatal("token published on cancellation")
			}
			after, err := s.RecentAuditLog(context.Background(), 100)
			if err != nil || len(before) != len(after) {
				t.Fatalf("audit changed: %d -> %d, %v", len(before), len(after), err)
			}
		}
	}
}
