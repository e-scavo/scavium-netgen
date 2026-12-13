package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Creation fingerprints must preserve the initial canonicalization and work
// across a real Close/Open; newly added checks must not reject valid replays.
func TestAdmin5992CreateReceiptsCanonicalAcrossReopen(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "reopen5992.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	token := domain.FaucetTokenCatalogEntry{
		ID: "token5992", Name: "  Named token  ", Symbol: "  NOR  ",
		Type: domain.TokenTypeNative, Enabled: true, Source: "  admin  ",
		Metadata: "  metadata  ", AmountWei: big.NewInt(1),
	}
	if _, err := s.CreateFaucetTokenWithAuditKey(ctx, token, " operator ", "tokenkey5992"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateCampaignWithAudit(ctx, domain.Campaign{ID: "campaign5992", Name: "Campaign", Scope: domain.CampaignScopePublic, Enabled: true}, "operator"); err != nil {
		t.Fatal(err)
	}
	invite := domain.InvitationCode{Code: " invite5992 ", CampaignID: " campaign5992 ", MaxUses: 2, Enabled: true}
	if _, err := s.CreateInvitationCodeWithAuditKey(ctx, invite, " operator ", "invitekey5992"); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	got, err := s.CreateFaucetTokenWithAuditKey(ctx, token, " operator ", "tokenkey5992")
	if err != nil {
		t.Fatalf("token replay after reopen: %v", err)
	}
	if got.Name != "Named token" || got.Symbol != "NOR" || got.Metadata != "metadata" || got.DailyBudgetWei != nil {
		t.Fatalf("token canonicalization lost: %+v", got)
	}
	gotInvite, err := s.CreateInvitationCodeWithAuditKey(ctx, invite, " operator ", "invitekey5992")
	if err != nil {
		t.Fatalf("invitation replay after reopen: %v", err)
	}
	if gotInvite.Code != "invite5992" || gotInvite.CampaignID != "campaign5992" {
		t.Fatalf("invitation canonicalization lost: %+v", gotInvite)
	}
}
