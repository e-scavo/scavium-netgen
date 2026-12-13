package sqlite

import (
	"context"
	"fmt"
	"math/big"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter3644: concurrent approvals must serialize invitation redemption with
// the durable claim insert. A single-use invitation cannot approve twice.
func TestClaim3644ConcurrentSingleUseInvitation(t *testing.T) {
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "invite-concurrency.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	campaign := domain.Campaign{ID: "invite-3644", Name: "Single use", Scope: domain.CampaignScopeInvite, Enabled: true, CreatedAt: now, UpdatedAt: now}
	if _, err := s.CreateCampaign(ctx, campaign); err != nil {
		t.Fatal(err)
	}
	invite := domain.InvitationCode{Code: "ONCE-3644", CampaignID: campaign.ID, MaxUses: 1, Enabled: true, CreatedAt: now, UpdatedAt: now}
	if _, err := s.CreateInvitationCode(ctx, invite); err != nil {
		t.Fatal(err)
	}
	start, end := now.Add(-time.Hour), now.Add(time.Hour)
	gate := make(chan struct{})
	outcomes := make(chan string, 2)
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-gate
			claim := testClaim(fmt.Sprintf("invite-3644-%d", i))
			claim.TokenID = "native"
			claim.AmountWei = big.NewInt(1)
			claim.CampaignID = campaign.ID
			claim.InvitationCode = invite.Code
			claim.CreatedAt = now
			claim.UpdatedAt = now
			_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, claim, claim.ID, "native", start, end, big.NewInt(10), campaign.ID, nil, []domain.ClaimStatus{domain.ClaimStatusQueued})
			if err != nil {
				outcomes <- "error:" + err.Error()
			} else if reason != "" {
				outcomes <- reason
			} else {
				outcomes <- "accepted"
			}
		}(i)
	}
	close(gate)
	wg.Wait()
	close(outcomes)
	accepted, rejected := 0, 0
	for result := range outcomes {
		switch result {
		case "accepted":
			accepted++
		case "invalid_invitation_code":
			rejected++
		default:
			t.Fatalf("unexpected result %q", result)
		}
	}
	if accepted != 1 || rejected != 1 {
		t.Fatalf("accepted=%d rejected=%d", accepted, rejected)
	}
	stored, err := s.GetInvitationCode(ctx, invite.Code)
	if err != nil || stored.Uses != 1 {
		t.Fatalf("invitation uses=%d err=%v", stored.Uses, err)
	}
	usage, err := s.DailyClaimAmountWeiForToken(ctx, "native", start, end, []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err != nil || usage.Cmp(big.NewInt(1)) != 0 {
		t.Fatalf("usage=%v err=%v", usage, err)
	}
}

// Iter3645: a disabled campaign must not redeem an otherwise valid invitation
// or leave a claim behind, even if a preflight previously saw it enabled.
func TestClaim3645DisabledCampaignPreservesInvitationAndBudget(t *testing.T) {
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "invite-disabled.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	campaign := domain.Campaign{ID: "invite-3645", Name: "Disabled", Scope: domain.CampaignScopeInvite, Enabled: true, CreatedAt: now, UpdatedAt: now}
	if _, err = s.CreateCampaign(ctx, campaign); err != nil {
		t.Fatal(err)
	}
	invite := domain.InvitationCode{Code: "ONCE-3645", CampaignID: campaign.ID, MaxUses: 1, Enabled: true, CreatedAt: now, UpdatedAt: now}
	if _, err = s.CreateInvitationCode(ctx, invite); err != nil {
		t.Fatal(err)
	}
	if err = s.DisableCampaign(ctx, campaign.ID); err != nil {
		t.Fatal(err)
	}
	claim := testClaim("invite-3645-rejected")
	claim.TokenID = "native"
	claim.AmountWei = big.NewInt(5)
	claim.CampaignID = campaign.ID
	claim.InvitationCode = invite.Code
	claim.CreatedAt = now
	claim.UpdatedAt = now
	start, end := now.Add(-time.Hour), now.Add(time.Hour)
	_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, claim, claim.ID, "native", start, end, big.NewInt(5), campaign.ID, nil, []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err != nil || reason != "invalid_campaign" {
		t.Fatalf("reason=%q err=%v", reason, err)
	}
	if _, err = s.GetClaim(ctx, claim.ID); err == nil {
		t.Fatal("disabled campaign persisted a claim")
	}
	stored, err := s.GetInvitationCode(ctx, invite.Code)
	if err != nil || stored.Uses != 0 {
		t.Fatalf("uses=%d err=%v", stored.Uses, err)
	}
	used, err := s.DailyClaimAmountWeiForToken(ctx, "native", start, end, []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err != nil || used.Sign() != 0 {
		t.Fatalf("usage=%v err=%v", used, err)
	}
}

// Iter3646: an idempotent retry must return the original approval without
// consuming a second invitation use, including after the invitation is full.
func TestClaim3646InvitationIdempotentReplayDoesNotRedeemAgain(t *testing.T) {
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "invite-replay.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	campaign := domain.Campaign{ID: "invite-3646", Name: "Replay", Scope: domain.CampaignScopeInvite, Enabled: true, CreatedAt: now, UpdatedAt: now}
	if _, err = s.CreateCampaign(ctx, campaign); err != nil {
		t.Fatal(err)
	}
	invite := domain.InvitationCode{Code: "ONCE-3646", CampaignID: campaign.ID, MaxUses: 1, Enabled: true, CreatedAt: now, UpdatedAt: now}
	if _, err = s.CreateInvitationCode(ctx, invite); err != nil {
		t.Fatal(err)
	}
	claim := testClaim("invite-3646-claim")
	claim.TokenID = "native"
	claim.AmountWei = big.NewInt(2)
	claim.CampaignID = campaign.ID
	claim.InvitationCode = invite.Code
	claim.CreatedAt = now
	claim.UpdatedAt = now
	start, end := now.Add(-time.Hour), now.Add(time.Hour)
	write := func() (domain.Claim, string, error) {
		result, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, claim, "replay-3646", "native", start, end, big.NewInt(5), campaign.ID, nil, []domain.ClaimStatus{domain.ClaimStatusQueued})
		return result, reason, err
	}
	first, reason, err := write()
	if err != nil || reason != "" {
		t.Fatalf("first reason=%q err=%v", reason, err)
	}
	second, reason, err := write()
	if err != nil || reason != "" || second.ID != first.ID {
		t.Fatalf("replay id=%q reason=%q err=%v", second.ID, reason, err)
	}
	stored, err := s.GetInvitationCode(ctx, invite.Code)
	if err != nil || stored.Uses != 1 {
		t.Fatalf("uses=%d err=%v", stored.Uses, err)
	}
	used, err := s.DailyClaimAmountWeiForToken(ctx, "native", start, end, []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err != nil || used.Cmp(big.NewInt(2)) != 0 {
		t.Fatalf("usage=%v err=%v", used, err)
	}
}
