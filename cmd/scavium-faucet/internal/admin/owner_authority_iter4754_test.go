package admin

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestOwner4754DisabledCampaignCannotRegainTransferredToken(t *testing.T) {
	ctx := context.Background()
	s := NewInMemoryAdminService()
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	next := common.HexToAddress("0x2222222222222222222222222222222222222222")
	token := TokenRequest{ID: "owner-4754", Symbol: "OWN", Name: "Owned", Type: string(domain.TokenTypeERC20), Address: "0x3333333333333333333333333333333333333333", Decimals: 18, AmountWei: "100", Enabled: true, OwnerAddress: owner.Hex()}
	if _, err := s.CreateToken(ctx, token, "operator"); err != nil {
		t.Fatal(err)
	}
	camp := CampaignRequest{ID: "campaign-4754", Name: "Owned", TokenID: token.ID, Scope: "public", Enabled: true}
	if _, err := s.CreateOwnerCampaign(ctx, owner, camp, "owner"); err != nil {
		t.Fatal(err)
	}
	if err := s.DisableOwnerCampaign(ctx, owner, camp.ID, "owner"); err != nil {
		t.Fatal(err)
	}
	token.OwnerAddress = next.Hex()
	if _, err := s.UpdateToken(ctx, token.ID, token, "operator"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.UpdateOwnerCampaign(ctx, owner, camp.ID, camp, "owner"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("old owner regained campaign: %v", err)
	}
	if _, err := s.UpdateOwnerCampaign(ctx, next, camp.ID, camp, "owner"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("new owner hijacked old campaign: %v", err)
	}
	rows, err := s.ListCampaigns(ctx, 10, 0)
	if err != nil || len(rows) != 1 || rows[0].Enabled {
		t.Fatalf("unexpected campaign state: %+v %v", rows, err)
	}
}

func TestOwner4755ConcurrentCampaignUpdateAndCatalogTransfer(t *testing.T) {
	ctx := context.Background()
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	next := common.HexToAddress("0x2222222222222222222222222222222222222222")
	for round := 0; round < 40; round++ {
		s := NewInMemoryAdminService()
		token := TokenRequest{ID: "owner-4755", Symbol: "OWN", Name: "Owned", Type: string(domain.TokenTypeERC20), Address: "0x3333333333333333333333333333333333333333", Decimals: 18, AmountWei: "100", Enabled: true, OwnerAddress: owner.Hex()}
		if _, err := s.CreateToken(ctx, token, "operator"); err != nil {
			t.Fatal(err)
		}
		camp := CampaignRequest{ID: "campaign-4755", Name: "Owned", TokenID: token.ID, Scope: "public", Enabled: false}
		if _, err := s.CreateOwnerCampaign(ctx, owner, camp, "owner"); err != nil {
			t.Fatal(err)
		}
		camp.Enabled = true
		token.OwnerAddress = next.Hex()
		var wg sync.WaitGroup
		wg.Add(2)
		errs := make(chan error, 2)
		go func() {
			defer wg.Done()
			_, err := s.UpdateOwnerCampaign(ctx, owner, camp.ID, camp, "owner")
			errs <- err
		}()
		go func() { defer wg.Done(); _, err := s.UpdateToken(ctx, token.ID, token, "operator"); errs <- err }()
		wg.Wait()
		close(errs)
		successes := 0
		for err := range errs {
			if err == nil {
				successes++
			}
		}
		if successes != 1 {
			t.Fatalf("round %d: expected exactly one winner, got %d", round, successes)
		}
		campaigns, err := s.ListCampaigns(ctx, 10, 0)
		if err != nil {
			t.Fatal(err)
		}
		tokens, err := s.ListTokens(ctx, true, 10, 0)
		if err != nil {
			t.Fatal(err)
		}
		if len(campaigns) != 1 || len(tokens) != 1 || (campaigns[0].Enabled && tokens[0].OwnerAddress != owner) {
			t.Fatalf("round %d inconsistent authority", round)
		}
	}
}

func TestOwner4756CanceledMutationDoesNotTransferAuthority(t *testing.T) {
	ctx := context.Background()
	s := NewInMemoryAdminService()
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	token := TokenRequest{ID: "owner-4756", Symbol: "OWN", Name: "Owned", Type: string(domain.TokenTypeERC20), Address: "0x3333333333333333333333333333333333333333", Decimals: 18, AmountWei: "100", Enabled: true, OwnerAddress: owner.Hex()}
	if _, err := s.CreateToken(ctx, token, "operator"); err != nil {
		t.Fatal(err)
	}
	camp := CampaignRequest{ID: "campaign-4756", Name: "Owned", TokenID: token.ID, Scope: "public", Enabled: false}
	if _, err := s.CreateOwnerCampaign(ctx, owner, camp, "owner"); err != nil {
		t.Fatal(err)
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	camp.Enabled = true
	if _, err := s.UpdateOwnerCampaign(canceled, owner, camp.ID, camp, "owner"); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled update: %v", err)
	}
	if err := s.DisableOwnerCampaign(canceled, owner, camp.ID, "owner"); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled disable: %v", err)
	}
	rows, err := s.ListCampaigns(ctx, 10, 0)
	if err != nil || len(rows) != 1 || rows[0].Enabled {
		t.Fatalf("canceled request changed campaign: %+v %v", rows, err)
	}
}
