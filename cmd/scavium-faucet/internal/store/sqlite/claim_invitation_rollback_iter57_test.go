package sqlite

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"

	"github.com/ethereum/go-ethereum/common"
)

// A failed claim insert must not spend an invitation or a Wallet challenge.
// This exercises the combined writer after invitation redemption, not merely
// an early validation rejection.
func TestWalletClaimInsertRollbackRestoresInvitationIter57(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	campaign := domain.Campaign{ID: "iter57-campaign", Name: "Rollback", Scope: domain.CampaignScopeInvite, Enabled: true, CreatedAt: now, UpdatedAt: now}
	if _, err := s.CreateCampaign(ctx, campaign); err != nil {
		t.Fatal(err)
	}
	invite := domain.InvitationCode{Code: "ITER57-INVITE", CampaignID: campaign.ID, MaxUses: 1, Enabled: true, CreatedAt: now, UpdatedAt: now}
	if _, err := s.CreateInvitationCode(ctx, invite); err != nil {
		t.Fatal(err)
	}
	ch := faucet.WalletChallenge{ID: "iter57-ch", Address: owner, Nonce: "nonce", Message: "message", CreatedAt: now, ExpiresAt: now.Add(5 * time.Minute)}
	if _, err := s.CreateWalletChallenge(ctx, ch); err != nil {
		t.Fatal(err)
	}
	day := now.Truncate(24 * time.Hour)
	claim := domain.Claim{ID: "iter57-claim", Address: owner, TokenID: "SCV", TokenSymbol: "SCV", AmountWei: big.NewInt(1), Status: domain.ClaimStatusReceived, CampaignID: campaign.ID, InvitationCode: invite.Code, CreatedAt: now, UpdatedAt: now}
	// A pre-existing ID forces the INSERT to fail after the invitation UPDATE.
	existing := claim
	existing.CampaignID = ""
	existing.InvitationCode = ""
	if _, err := s.CreateClaim(ctx, existing); err != nil {
		t.Fatal(err)
	}
	write := func() error {
		_, _, reason, err := s.CreateClaimWithWalletChallenge(ctx, claim, "", claim.TokenID, day, day.Add(24*time.Hour), nil, campaign.ID, nil, []domain.ClaimStatus{domain.ClaimStatusReceived}, true, ch.ID, now.Add(time.Minute))
		if err == nil && reason != "" {
			return errors.New("claim rejected: " + reason)
		}
		return err
	}
	if err := write(); err == nil {
		t.Fatal("expected duplicate claim ID error")
	}
	got, err := s.GetInvitationCode(ctx, invite.Code)
	if err != nil {
		t.Fatal(err)
	}
	if got.Uses != 0 {
		t.Fatalf("failed insert spent invitation: %d", got.Uses)
	}
	if _, err := s.GetWalletChallenge(ctx, ch.ID, owner, now.Add(time.Minute)); err != nil {
		t.Fatalf("failed insert spent challenge: %v", err)
	}
	// A new ID can reuse both resources and commit atomically.
	claim.ID = "iter57-retry"
	if err := write(); err != nil {
		t.Fatalf("valid retry: %v", err)
	}
	got, err = s.GetInvitationCode(ctx, invite.Code)
	if err != nil {
		t.Fatal(err)
	}
	if got.Uses != 1 {
		t.Fatalf("expected exactly one invitation use: %d", got.Uses)
	}
	if _, err := s.GetWalletChallenge(ctx, ch.ID, owner, now.Add(time.Minute)); !errors.Is(err, domain.ErrWalletChallengeInvalid) {
		t.Fatalf("challenge not consumed: %v", err)
	}
}
