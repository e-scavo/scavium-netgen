package admin

import (
	"context"
	"errors"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestReview4778RejectsUnattributedDecisionWithoutMutation(t *testing.T) {
	for _, adapter := range []string{"memory", "facade"} {
		t.Run(adapter, func(t *testing.T) {
			memory := NewInMemoryAdminService()
			ctx := context.Background()
			memory.mu.Lock()
			memory.tokenRegistrations["review-4778"] = domain.FaucetTokenRegistration{ID: "review-4778", TokenID: "token-4778", Status: domain.TokenRegistrationPending}
			memory.mu.Unlock()
			var review func(context.Context, string, RegistrationReviewRequest, string) (domain.FaucetTokenRegistration, error)
			if adapter == "memory" {
				review = memory.ReviewTokenRegistration
			} else {
				facade := NewSQLiteReadAdminService(nil)
				facade.fallback = memory
				review = facade.ReviewTokenRegistration
			}
			for _, actor := range []string{"", " \t "} {
				for _, status := range []string{"approved", "rejected"} {
					_, err := review(ctx, "review-4778", RegistrationReviewRequest{Status: status}, actor)
					if !errors.Is(err, ErrInvalidCampaign) {
						t.Fatalf("actor %q status %q: %v", actor, status, err)
					}
				}
			}
			memory.mu.RLock()
			reg := memory.tokenRegistrations["review-4778"]
			_, tokenCreated := memory.dynamicTokens["token-4778"]
			memory.mu.RUnlock()
			if reg.Status != domain.TokenRegistrationPending || tokenCreated {
				t.Fatalf("unattributed review mutated state: %+v token=%v", reg, tokenCreated)
			}
		})
	}
}
