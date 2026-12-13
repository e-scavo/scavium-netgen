package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestApproval3358InviteCampaignAtomicRedemption(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "invite.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	id := "invite-campaign-3358"
	if _, err = s.CreateCampaign(ctx, domain.Campaign{ID: id, Name: "Invite", Scope: domain.CampaignScopeInvite, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	code := "inv-3358"
	if _, err = s.CreateInvitationCode(ctx, domain.InvitationCode{Code: code, CampaignID: id, Enabled: true, MaxUses: 1}); err != nil {
		t.Fatal(err)
	}
	approve := func(suffix string) (string, error) {
		c := testClaim(suffix)
		c.TokenID = "native"
		c.AmountWei = big.NewInt(2)
		c.CampaignID = id
		c.InvitationCode = code
		_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, c, "", c.TokenID, now.Add(-time.Hour), now.Add(time.Hour), nil, id, nil, nil)
		return reason, err
	}
	if reason, err := approve("invite-first-3358"); err != nil || reason != "" {
		t.Fatalf("first %s %v", reason, err)
	}
	if reason, err := approve("invite-second-3358"); err != nil || reason != "invalid_invitation_code" {
		t.Fatalf("second %s %v", reason, err)
	}
	var uses, n int
	if err = s.db.QueryRowContext(ctx, "SELECT uses FROM invitation_codes WHERE code=?", code).Scan(&uses); err != nil {
		t.Fatal(err)
	}
	if err = s.db.QueryRowContext(ctx, "SELECT count(*) FROM requests WHERE campaign_id=?", id).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if uses != 1 || n != 1 {
		t.Fatalf("uses=%d requests=%d", uses, n)
	}
}

func TestApproval3359AllowlistCampaignRejectsUnknownAddress(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "allow.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	id := "allow-campaign-3359"
	if _, err = s.CreateCampaign(ctx, domain.Campaign{ID: id, Name: "Allow", Scope: domain.CampaignScopeAllowlist, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	c := testClaim("allow-first-3359")
	c.TokenID = "native"
	c.AmountWei = big.NewInt(2)
	c.CampaignID = id
	attempt := func(c domain.Claim) (string, error) {
		_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, c, "", c.TokenID, now.Add(-time.Hour), now.Add(time.Hour), nil, id, nil, nil)
		return reason, err
	}
	if reason, err := attempt(c); err != nil || reason != "invalid_campaign" {
		t.Fatalf("unlisted %s %v", reason, err)
	}
	if err = s.AddCampaignAllowlistEntry(ctx, domain.CampaignAllowlistEntry{CampaignID: id, Address: c.Address}); err != nil {
		t.Fatal(err)
	}
	if reason, err := attempt(c); err != nil || reason != "" {
		t.Fatalf("listed %s %v", reason, err)
	}
	ev, err := s.InspectHistoricalPolicyEvidence3297(ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !ev.PolicyProvenanceAvailable || ev.CampaignScope != "allowlist" {
		t.Fatalf("evidence %+v", ev)
	}
}
