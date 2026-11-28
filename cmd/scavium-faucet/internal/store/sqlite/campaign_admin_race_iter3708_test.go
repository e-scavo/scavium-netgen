package sqlite

import (
	"context"
	"math/big"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"sync"
	"testing"
	"time"
)

// Both administrative entry points must serialize a budget reduction with
// a claim approval; neither may commit a state below already accepted usage.
func TestCampaign3708BothAdminWritersRaceClaim(t *testing.T) {
	for _, audited := range []bool{false, true} {
		for attempt := 0; attempt < 8; attempt++ {
			s := openTempStore(t)
			ctx := context.Background()
			now := time.Now().UTC().Truncate(time.Second)
			c, err := s.CreateCampaign(ctx, domain.Campaign{ID: "admin-race-3708", Name: "Race", Scope: domain.CampaignScopePublic, BudgetWei: big.NewInt(10), Enabled: true, CreatedAt: now, UpdatedAt: now})
			if err != nil {
				t.Fatal(err)
			}
			claim := testClaim("admin-race-3708-claim")
			claim.TokenID = "native"
			claim.CampaignID = c.ID
			claim.AmountWei = big.NewInt(7)
			claim.CreatedAt = now
			claim.UpdatedAt = now
			start := make(chan struct{})
			var wg sync.WaitGroup
			var claimErr, adminErr error
			var reason string
			wg.Add(2)
			go func() {
				defer wg.Done()
				<-start
				_, _, reason, claimErr = s.CreateClaimWithIdempotencyAndBudgets(ctx, claim, claim.ID, "native", now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(100), c.ID, big.NewInt(10), []domain.ClaimStatus{domain.ClaimStatusQueued})
			}()
			go func() {
				defer wg.Done()
				<-start
				edit := c
				edit.BudgetWei = big.NewInt(5)
				if audited {
					_, adminErr = s.UpdateCampaignWithAudit(ctx, edit, "operator")
				} else {
					_, adminErr = s.UpdateCampaign(ctx, edit)
				}
			}()
			close(start)
			wg.Wait()
			got, err := s.GetCampaign(ctx, c.ID)
			if err != nil {
				t.Fatal(err)
			}
			if claimErr == nil && reason == "" && adminErr == nil {
				t.Fatalf("audited=%v attempt=%d: committed claim and below-usage budget %v", audited, attempt, got.BudgetWei)
			}
			if claimErr == nil && reason == "" && got.BudgetWei.Cmp(big.NewInt(7)) < 0 {
				t.Fatalf("audited=%v attempt=%d: approved claim with budget %v", audited, attempt, got.BudgetWei)
			}
			if err := s.Close(); err != nil {
				t.Fatal(err)
			}
		}
	}
}
