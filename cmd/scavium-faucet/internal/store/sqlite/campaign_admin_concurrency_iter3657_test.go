package sqlite

import (
	"context"
	"math/big"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"sync"
	"testing"
	"time"
)

// A concurrent budget reduction and claim must serialize: if both succeed,
// the final finite budget must cover the committed claim.
func TestCampaign3657AdminReductionRacesClaim(t *testing.T) {
	for i := 0; i < 12; i++ {
		ctx := context.Background()
		s := openTempStore(t)
		now := time.Now().UTC().Truncate(time.Second)
		c, err := s.CreateCampaign(ctx, domain.Campaign{ID: "admin-race", Name: "Race", Scope: domain.CampaignScopePublic, BudgetWei: big.NewInt(10), Enabled: true, CreatedAt: now, UpdatedAt: now})
		if err != nil {
			t.Fatal(err)
		}
		claim := testClaim("admin-race-claim")
		claim.TokenID = "native"
		claim.CampaignID = c.ID
		claim.AmountWei = big.NewInt(7)
		claim.CreatedAt = now
		claim.UpdatedAt = now
		start := make(chan struct{})
		var wg sync.WaitGroup
		var claimErr, adminErr error
		var claimReason string
		wg.Add(2)
		go func() {
			defer wg.Done()
			<-start
			_, _, claimReason, claimErr = s.CreateClaimWithIdempotencyAndBudgets(ctx, claim, claim.ID, "native", now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(100), c.ID, big.NewInt(10), []domain.ClaimStatus{domain.ClaimStatusQueued})
		}()
		go func() {
			defer wg.Done()
			<-start
			edited := c
			edited.BudgetWei = big.NewInt(5)
			_, adminErr = s.UpdateCampaignWithAudit(ctx, edited, "operator")
		}()
		close(start)
		wg.Wait()
		persisted, err := s.GetCampaign(ctx, c.ID)
		if err != nil {
			t.Fatal(err)
		}
		if adminErr == nil && claimErr == nil && claimReason == "" && persisted.BudgetWei.Cmp(big.NewInt(7)) < 0 {
			t.Fatalf("iteration %d: both writes committed, budget %s below claim 7", i, persisted.BudgetWei)
		}
		s.Close()
	}
}

// A stale preflight budget supplied by a caller must not override an
// administrative edit that committed before the claim transaction starts.
func TestCampaign3658ClaimReloadsAdministrativeBudget(t *testing.T) {
	ctx := context.Background()
	s := openTempStore(t)
	defer s.Close()
	now := time.Now().UTC().Truncate(time.Second)
	c, err := s.CreateCampaign(ctx, domain.Campaign{ID: "admin-stale", Name: "Stale", Scope: domain.CampaignScopePublic, BudgetWei: big.NewInt(10), Enabled: true, CreatedAt: now, UpdatedAt: now})
	if err != nil {
		t.Fatal(err)
	}
	c.BudgetWei = big.NewInt(5)
	if _, err = s.UpdateCampaign(ctx, c); err != nil {
		t.Fatal(err)
	}
	claim := testClaim("admin-stale-claim")
	claim.TokenID = "native"
	claim.CampaignID = c.ID
	claim.AmountWei = big.NewInt(7)
	claim.CreatedAt = now
	claim.UpdatedAt = now
	_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, claim, claim.ID, "native", now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(100), c.ID, big.NewInt(10), []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err != nil {
		t.Fatal(err)
	}
	if reason == "" {
		t.Fatal("stale caller budget bypassed committed administrative reduction")
	}
	if _, err = s.GetClaim(ctx, claim.ID); err == nil {
		t.Fatal("rejected claim persisted")
	}
}
