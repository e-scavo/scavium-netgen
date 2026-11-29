package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestCampaign4563AllowlistAndAccountingRejectAliases(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	c := domain.Campaign{ID: "campaign4563", Name: "Campaign", Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now}
	if _, err := s.CreateCampaign(ctx, c); err != nil {
		t.Fatal(err)
	}
	addr := common.HexToAddress("0x0000000000000000000000000000000000004563")
	if err := s.AddCampaignAllowlistEntry(ctx, domain.CampaignAllowlistEntry{CampaignID: c.ID, Address: addr}); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{" campaign4563", "campaign4563 ", ""} {
		if err := s.AddCampaignAllowlistEntry(ctx, domain.CampaignAllowlistEntry{CampaignID: id, Address: addr}); err == nil {
			t.Fatalf("add alias %q", id)
		}
		if _, err := s.IsAddressAllowlisted(ctx, id, addr); err == nil {
			t.Fatalf("read alias %q", id)
		}
		if err := s.RemoveCampaignAllowlistEntry(ctx, id, addr); err == nil {
			t.Fatalf("remove alias %q", id)
		}
		if _, err := s.CampaignUsage(ctx, id, nil); err == nil {
			t.Fatalf("usage alias %q", id)
		}
	}
	ok, err := s.IsAddressAllowlisted(ctx, c.ID, addr)
	if err != nil || !ok {
		t.Fatalf("allowlist altered: %v %v", ok, err)
	}
	if _, err := s.CampaignUsage(ctx, c.ID, nil); err != nil {
		t.Fatal(err)
	}
	if err := s.RemoveCampaignAllowlistEntry(ctx, c.ID, addr); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DailyClaimAmountWeiForToken(ctx, " token4563 ", now.Add(-time.Hour), now, nil); err == nil {
		t.Fatal("token alias accepted")
	}
	if _, err := s.DailyClaimAmountWeiForToken(ctx, "token4563", now.Add(-time.Hour), now, nil); err != nil {
		t.Fatal(err)
	}
	_ = big.NewInt(0)
}
