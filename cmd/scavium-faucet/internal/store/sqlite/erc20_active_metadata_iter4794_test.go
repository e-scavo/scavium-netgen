package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"math/big"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
)

func TestERC204794OwnerCampaignMetadataUpdate(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	owner := common.HexToAddress("0x00000000000000000000000000000000000000a1")
	addr := common.HexToAddress("0x00000000000000000000000000000000000000a2")
	token, err := s.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "erc204794", Symbol: "T", Name: "Original", Type: domain.TokenTypeERC20, Address: addr, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1), Enabled: true, OwnerAddress: owner})
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.CreateOwnerCampaignWithAudit(ctx, owner, domain.Campaign{ID: "camp4794", Name: "Campaign", TokenID: token.ID, Scope: domain.CampaignScopePublic, Enabled: true}, "owner")
	if err != nil {
		t.Fatalf("create active owner campaign: %v", err)
	}
	token.Metadata = "updated"
	token.DailyBudgetWei = big.NewInt(2)
	if _, err = s.UpdateFaucetToken(ctx, token); err != nil {
		t.Fatalf("direct metadata: %v", err)
	}
	token.Metadata = "updated-again"
	if _, err = s.UpdateFaucetTokenWithAudit(ctx, token, "operator"); err != nil {
		t.Fatalf("audited metadata: %v", err)
	}
	token.OwnerAddress = common.HexToAddress("0x00000000000000000000000000000000000000b2")
	if _, err = s.UpdateFaucetTokenWithAudit(ctx, token, "operator"); err == nil {
		t.Fatal("active ERC20 campaign permitted ownership transfer")
	}
	got, err := s.GetFaucetToken(ctx, token.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.OwnerAddress != owner || got.Metadata != "updated-again" {
		t.Fatalf("unexpected state: %+v", got)
	}
}

func TestERC204795ConcurrentOwnerTransferAndMetadata(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	owner := common.HexToAddress("0x00000000000000000000000000000000000000a1")
	addr := common.HexToAddress("0x00000000000000000000000000000000000000a2")
	token, err := s.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "erc204795", Symbol: "T", Name: "Original", Type: domain.TokenTypeERC20, Address: addr, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1), Enabled: true, OwnerAddress: owner})
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.CreateOwnerCampaignWithAudit(ctx, owner, domain.Campaign{ID: "camp4795", Name: "Campaign", TokenID: token.ID, Scope: domain.CampaignScopePublic, Enabled: true}, "owner")
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 20; i++ {
		safe := token
		safe.Metadata = "safe"
		transfer := token
		transfer.OwnerAddress = common.HexToAddress("0x00000000000000000000000000000000000000b2")
		results := make(chan error, 2)
		go func() { _, e := s.UpdateFaucetTokenWithAudit(ctx, safe, "operator"); results <- e }()
		go func() { _, e := s.UpdateFaucetTokenWithAudit(ctx, transfer, "operator"); results <- e }()
		a, b := <-results, <-results
		if a == nil && b == nil {
			t.Fatalf("round %d accepted both competing operations", i)
		}
		// SQLITE_BUSY is a valid transient outcome under concurrent writers;
		// the invariant is that the active owner cannot be transferred.
		if _, e := s.UpdateFaucetTokenWithAudit(ctx, safe, "operator"); e != nil {
			t.Fatalf("round %d safe metadata retry: %v", i, e)
		}
		current, e := s.GetFaucetToken(ctx, token.ID)
		if e != nil {
			t.Fatal(e)
		}
		if current.OwnerAddress != owner {
			t.Fatalf("round %d transferred active authority", i)
		}
	}
}
