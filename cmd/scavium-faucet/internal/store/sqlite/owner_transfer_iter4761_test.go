package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Both audited and direct catalog writes must preserve owner authority while
// any campaign referencing the token is active.
func TestOwner4761CatalogTransferInterlock(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	ownerA := common.HexToAddress("0x00000000000000000000000000000000000000a1")
	ownerB := common.HexToAddress("0x00000000000000000000000000000000000000b2")
	token, err := s.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "token4761", Symbol: "T", Name: "Original", Type: domain.TokenTypeNative, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1), Enabled: true, OwnerAddress: ownerA})
	if err != nil {
		t.Fatal(err)
	}
	c, err := s.CreateCampaign(ctx, domain.Campaign{ID: "camp4761", Name: "Campaign", TokenID: token.ID, Scope: domain.CampaignScopePublic, CreatedAt: time.Now().UTC()})
	if err != nil {
		t.Fatal(err)
	}
	if err = s.SetCampaignEnabled(ctx, c.ID, true); err != nil {
		t.Fatal(err)
	}
	token.OwnerAddress = ownerB
	if _, err = s.UpdateFaucetToken(ctx, token); err == nil {
		t.Fatal("direct transfer bypassed active campaign")
	}
	if _, err = s.UpdateFaucetTokenWithAudit(ctx, token, "admin"); err == nil {
		t.Fatal("audited transfer bypassed active campaign")
	}
	persisted, err := s.GetFaucetToken(ctx, token.ID)
	if err != nil {
		t.Fatal(err)
	}
	if persisted.OwnerAddress != ownerA {
		t.Fatal("failed transfer changed authority")
	}
	if err = s.SetCampaignEnabled(ctx, c.ID, false); err != nil {
		t.Fatal(err)
	}
	if _, err = s.UpdateFaucetTokenWithAudit(ctx, token, "admin"); err != nil {
		t.Fatalf("transfer after disable: %v", err)
	}
	persisted, err = s.GetFaucetToken(ctx, token.ID)
	if err != nil {
		t.Fatal(err)
	}
	if persisted.OwnerAddress != ownerB {
		t.Fatal("authorized transfer not persisted")
	}
}
