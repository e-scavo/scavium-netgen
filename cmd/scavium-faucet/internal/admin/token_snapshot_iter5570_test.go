package admin

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"math/big"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestIter5570UpdatedCatalogResultIsImmutableSnapshot(t *testing.T) {
	s := NewInMemoryAdminService()
	req := TokenRequest{ID: "asset5570", Symbol: "AST", Name: "Asset", Type: "erc20", Address: "0x1111111111111111111111111111111111111111", OwnerAddress: "0x2222222222222222222222222222222222222222", Decimals: 18, AmountWei: "10", DailyBudgetWei: "100", Enabled: true}
	ctx := context.Background()
	if _, err := s.CreateToken(ctx, req, "operator"); err != nil {
		t.Fatal(err)
	}
	req.AmountWei = "20"
	req.DailyBudgetWei = "200"
	updated, err := s.UpdateToken(ctx, req.ID, req, "operator")
	if err != nil {
		t.Fatal(err)
	}
	updated.AmountWei.SetInt64(9_000)
	updated.DailyBudgetWei.SetInt64(90_000)
	rows, err := s.ListTokens(ctx, true, 10, 0)
	if err != nil || len(rows) != 1 || rows[0].AmountWei.String() != "20" || rows[0].DailyBudgetWei.String() != "200" {
		t.Fatalf("update response gave write-through access to stored token: %+v, %v", rows, err)
	}
}

func TestIter5570ApprovedRegistrationAndCatalogOwnSeparateAmounts(t *testing.T) {
	s := NewInMemoryAdminService()
	ctx := context.Background()
	req := TokenRequest{ID: "asset5570reg", Symbol: "REG", Name: "Registered", Type: "erc20", Address: "0x1111111111111111111111111111111111111111", OwnerAddress: "0x2222222222222222222222222222222222222222", Decimals: 18, AmountWei: "25", DailyBudgetWei: "250", Enabled: true}
	// Set up an approved entry through the real review path, exercising the
	// catalog derivation without granting mutable access between the models.
	reg := domain.FaucetTokenRegistration{ID: "reg5570", TokenID: req.ID, Symbol: req.Symbol, Name: req.Name, Type: domain.TokenTypeERC20, AmountWei: big.NewInt(25), DailyBudgetWei: big.NewInt(250), Address: common.HexToAddress(req.Address), OwnerAddress: common.HexToAddress(req.OwnerAddress), Decimals: 18, Status: domain.TokenRegistrationPending}
	if _, err := s.CreatePendingTokenRegistration(ctx, reg); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ReviewTokenRegistration(ctx, reg.ID, RegistrationReviewRequest{Status: "approved"}, "operator"); err != nil {
		t.Fatal(err)
	}
	s.mu.Lock()
	storedReg := s.tokenRegistrations[reg.ID]
	storedToken := s.dynamicTokens[reg.TokenID]
	if storedReg.AmountWei == storedToken.AmountWei || storedReg.DailyBudgetWei == storedToken.DailyBudgetWei {
		s.mu.Unlock()
		t.Fatal("approved catalog and registration share mutable budget pointers")
	}
	s.mu.Unlock()
}
