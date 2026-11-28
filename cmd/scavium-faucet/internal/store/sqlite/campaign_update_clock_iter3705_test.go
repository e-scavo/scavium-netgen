package sqlite

import (
	"context"
	"math/big"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

// Both administrative entry points must derive mutation chronology from the
// server clock, not from stale or forged request metadata.
func TestCampaign3705UpdateClockServerOwned(t *testing.T) {
	for _, audited := range []bool{false, true} {
		for _, offset := range []time.Duration{-365 * 24 * time.Hour, 365 * 24 * time.Hour} {
			s := openTempStore(t)
			ctx := context.Background()
			now := time.Now().UTC()
			c, err := s.CreateCampaign(ctx, domain.Campaign{ID: "admin-clock-3705", Name: "Initial", Scope: domain.CampaignScopePublic, BudgetWei: big.NewInt(10), CreatedAt: now, UpdatedAt: now})
			if err != nil {
				t.Fatal(err)
			}
			c.Name = "Edited"
			c.UpdatedAt = now.Add(offset)
			before := time.Now().UTC()
			var updated domain.Campaign
			if audited {
				updated, err = s.UpdateCampaignWithAudit(ctx, c, "operator")
			} else {
				updated, err = s.UpdateCampaign(ctx, c)
			}
			after := time.Now().UTC()
			if err != nil {
				t.Fatal(err)
			}
			if updated.UpdatedAt.Before(before.Add(-time.Millisecond)) || updated.UpdatedAt.After(after.Add(time.Millisecond)) {
				t.Fatalf("audited=%v offset=%v: untrusted timestamp persisted: %v", audited, offset, updated.UpdatedAt)
			}
			persisted, err := s.GetCampaign(ctx, c.ID)
			if err != nil || !persisted.UpdatedAt.Equal(updated.UpdatedAt) {
				t.Fatalf("stored chronology mismatch: %v %v", persisted.UpdatedAt, err)
			}
			s.Close()
		}
	}
}

// A rejected administrative budget reduction must not change chronology,
// even if the request contains an arbitrary UpdatedAt value.
func TestCampaign3706RejectedBudgetEditPreservesChronology(t *testing.T) {
	for _, audited := range []bool{false, true} {
		s := openTempStore(t)
		ctx := context.Background()
		now := time.Now().UTC().Truncate(time.Second)
		c, err := s.CreateCampaign(ctx, domain.Campaign{ID: "admin-rejected-clock", Name: "Initial", Scope: domain.CampaignScopePublic, BudgetWei: big.NewInt(10), Enabled: true, CreatedAt: now, UpdatedAt: now})
		if err != nil {
			t.Fatal(err)
		}
		claim := testClaim("admin-rejected-clock-claim")
		claim.TokenID = "native"
		claim.CampaignID = c.ID
		claim.AmountWei = big.NewInt(7)
		claim.CreatedAt = now
		claim.UpdatedAt = now
		_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, claim, claim.ID, "native", now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(100), c.ID, big.NewInt(10), []domain.ClaimStatus{domain.ClaimStatusQueued})
		if err != nil || reason != "" {
			t.Fatalf("approval: reason=%q err=%v", reason, err)
		}
		edit := c
		edit.BudgetWei = big.NewInt(5)
		edit.UpdatedAt = now.Add(365 * 24 * time.Hour)
		if audited {
			_, err = s.UpdateCampaignWithAudit(ctx, edit, "operator")
		} else {
			_, err = s.UpdateCampaign(ctx, edit)
		}
		if err == nil {
			t.Fatalf("audited=%v: accepted reduction below committed usage", audited)
		}
		got, err := s.GetCampaign(ctx, c.ID)
		if err != nil {
			t.Fatal(err)
		}
		if got.BudgetWei.Cmp(big.NewInt(10)) != 0 || !got.UpdatedAt.Equal(c.UpdatedAt) {
			t.Fatalf("audited=%v: rejected edit changed state: budget=%v updated=%v", audited, got.BudgetWei, got.UpdatedAt)
		}
		s.Close()
	}
}
