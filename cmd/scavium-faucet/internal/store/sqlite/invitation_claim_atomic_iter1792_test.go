package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
)

// Iter1792: the combined claim/invitation writer is a separate redemption
// path. It must fail closed on corrupt invitation storage and preserve the
// claim/invitation atomicity, not just rely on standalone ConsumeInvitationCode.
func TestInvitation1792ClaimWriterRejectsCorruptCounter(t *testing.T) {
	cases := []struct{ name, mutation string }{
		{"overflow-unlimited", `UPDATE invitation_codes SET uses=9223372036854775807,max_uses=0`},
		{"negative-unlimited", `UPDATE invitation_codes SET uses=-1,max_uses=0`},
		{"blob-uses", `UPDATE invitation_codes SET uses=X'31'`},
		{"real-uses", `UPDATE invitation_codes SET uses=1.5`},
		{"negative-max", `UPDATE invitation_codes SET max_uses=-1`},
		{"blob-max", `UPDATE invitation_codes SET max_uses=X'31'`},
		{"real-max", `UPDATE invitation_codes SET max_uses=1.5`},
		{"invalid-enabled", `UPDATE invitation_codes SET enabled=2`},
		{"blob-created", `UPDATE invitation_codes SET created_at=X'31'`},
		{"blob-updated", `UPDATE invitation_codes SET updated_at=X'31'`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			now := time.Now().UTC().Truncate(time.Second)
			campaign := domain.Campaign{ID: "campaign-1792", Name: "Test", Scope: domain.CampaignScopeInvite, Enabled: true, CreatedAt: now, UpdatedAt: now}
			if _, err := s.CreateCampaign(ctx, campaign); err != nil {
				t.Fatal(err)
			}
			invite := domain.InvitationCode{Code: "invite-1792", CampaignID: campaign.ID, MaxUses: 2, Enabled: true, CreatedAt: now, UpdatedAt: now}
			if _, err := s.CreateInvitationCode(ctx, invite); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.Exec(tc.mutation); err != nil {
				t.Fatal(err)
			}
			var before, after string
			const snapshot = `SELECT quote(uses)||':'||quote(max_uses)||':'||quote(enabled)||':'||quote(created_at)||':'||quote(updated_at) FROM invitation_codes WHERE code='invite-1792'`
			if err := s.db.QueryRow(snapshot).Scan(&before); err != nil {
				t.Fatal(err)
			}
			ch := faucet.WalletChallenge{ID: "challenge-1792", Address: common.HexToAddress("0x1111111111111111111111111111111111111111"), Nonce: "nonce", Message: "message", CreatedAt: now, ExpiresAt: now.Add(5 * time.Minute)}
			if _, err := s.CreateWalletChallenge(ctx, ch); err != nil {
				t.Fatal(err)
			}
			day := now.Truncate(24 * time.Hour)
			claim := domain.Claim{ID: "claim-1792", Address: common.HexToAddress("0x1111111111111111111111111111111111111111"), TokenID: "SCV", TokenSymbol: "SCV", AmountWei: big.NewInt(1), Status: domain.ClaimStatusReceived, CampaignID: campaign.ID, InvitationCode: invite.Code, CreatedAt: now, UpdatedAt: now}
			_, _, reason, err := s.CreateClaimWithWalletChallenge(ctx, claim, "", claim.TokenID, day, day.Add(24*time.Hour), nil, campaign.ID, nil, []domain.ClaimStatus{domain.ClaimStatusReceived}, true, ch.ID, now.Add(time.Minute))
			if err != nil || reason != "invalid_invitation_code" {
				t.Fatalf("expected invalid invitation, reason=%q err=%v", reason, err)
			}
			if err := s.db.QueryRow(snapshot).Scan(&after); err != nil {
				t.Fatal(err)
			}
			if before != after {
				t.Fatalf("mutated invalid invitation: %s -> %s", before, after)
			}
			var n int
			if err := s.db.QueryRow(`SELECT COUNT(*) FROM requests WHERE id='claim-1792'`).Scan(&n); err != nil {
				t.Fatal(err)
			}
			if n != 0 {
				t.Fatal("claim persisted after rejected invitation")
			}
		})
	}
}

// Iter1793: an unlimited invitation can be redeemed at MaxInt64-1, but the
// next redemption must fail without wrapping the counter or inserting a claim.
func TestInvitation1793ClaimWriterUnlimitedBoundary(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	campaign := domain.Campaign{ID: "campaign-1793", Name: "Test", Scope: domain.CampaignScopeInvite, Enabled: true, CreatedAt: now, UpdatedAt: now}
	if _, err := s.CreateCampaign(ctx, campaign); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateInvitationCode(ctx, domain.InvitationCode{Code: "invite-1793", CampaignID: campaign.ID, Enabled: true, CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`UPDATE invitation_codes SET uses=9223372036854775806`); err != nil {
		t.Fatal(err)
	}
	day := now.Truncate(24 * time.Hour)
	redeem := func(id string) (string, error) {
		ch := faucet.WalletChallenge{ID: "challenge-" + id, Address: owner, Nonce: "nonce", Message: "message", CreatedAt: now, ExpiresAt: now.Add(5 * time.Minute)}
		if _, err := s.CreateWalletChallenge(ctx, ch); err != nil {
			return "", err
		}
		claim := domain.Claim{ID: id, Address: owner, TokenID: "SCV", TokenSymbol: "SCV", AmountWei: big.NewInt(1), Status: domain.ClaimStatusReceived, CampaignID: campaign.ID, InvitationCode: "invite-1793", CreatedAt: now, UpdatedAt: now}
		_, _, reason, err := s.CreateClaimWithWalletChallenge(ctx, claim, "", claim.TokenID, day, day.Add(24*time.Hour), nil, campaign.ID, nil, []domain.ClaimStatus{domain.ClaimStatusReceived}, true, ch.ID, now.Add(time.Minute))
		return reason, err
	}
	if reason, err := redeem("claim-1793-first"); err != nil || reason != "" {
		t.Fatalf("valid last use: %q %v", reason, err)
	}
	if reason, err := redeem("claim-1793-second"); err != nil || reason != "invalid_invitation_code" {
		t.Fatalf("overflow attempt: %q %v", reason, err)
	}
	var uses int64
	if err := s.db.QueryRow(`SELECT uses FROM invitation_codes WHERE code='invite-1793'`).Scan(&uses); err != nil {
		t.Fatal(err)
	}
	if uses != 9223372036854775807 {
		t.Fatalf("counter wrapped: %d", uses)
	}
	var n int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM requests WHERE id='claim-1793-second'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatal("overflow attempt persisted claim")
	}
}
