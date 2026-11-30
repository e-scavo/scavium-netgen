package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"math/big"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

func TestOwner4762ConcurrentTransferAndActivation(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	var seq int
	var name, path string
	if err := s.db.QueryRow(`PRAGMA database_list`).Scan(&seq, &name, &path); err != nil {
		t.Fatal(err)
	}
	other, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	a := common.HexToAddress("0x00000000000000000000000000000000000000a1")
	b := common.HexToAddress("0x00000000000000000000000000000000000000b2")
	token, err := s.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "token4762", Symbol: "T", Name: "Original", Type: domain.TokenTypeNative, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1), Enabled: true, OwnerAddress: a})
	if err != nil {
		t.Fatal(err)
	}
	c, err := s.CreateCampaign(ctx, domain.Campaign{ID: "camp4762", Name: "Campaign", TokenID: token.ID, Scope: domain.CampaignScopePublic, CreatedAt: time.Now().UTC()})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SetCampaignEnabled(ctx, c.ID, true); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 20; i++ {
		transfer := token
		transfer.OwnerAddress = b
		metadata := token
		metadata.Name = "updated"
		start := make(chan struct{})
		done := make(chan error, 2)
		go func() { <-start; _, e := other.UpdateFaucetTokenWithAudit(ctx, transfer, "admin"); done <- e }()
		go func() { <-start; _, e := s.UpdateFaucetTokenWithAudit(ctx, metadata, "admin"); done <- e }()
		close(start)
		<-done
		<-done
		current, err := s.GetFaucetToken(ctx, token.ID)
		if err != nil {
			t.Fatal(err)
		}
		if current.OwnerAddress != a {
			t.Fatalf("iteration %d: transferred active campaign authority", i)
		}
		campaign, err := s.GetCampaign(ctx, c.ID)
		if err != nil {
			t.Fatal(err)
		}
		if !campaign.Enabled {
			t.Fatal("catalog update changed campaign state")
		}
	}
}
