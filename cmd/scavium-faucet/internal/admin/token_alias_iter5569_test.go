package admin

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestIter5569AdminCatalogBudgetCannotChangeThroughResponse(t *testing.T) {
	ctx := context.Background()
	s := NewInMemoryAdminService()
	req := TokenRequest{ID: "asset5569", Symbol: "AST", Name: "Asset", Type: "erc20", Address: "0x1111111111111111111111111111111111111111", OwnerAddress: "0x2222222222222222222222222222222222222222", Decimals: 18, AmountWei: "10", DailyBudgetWei: "100", Enabled: true}
	created, err := s.CreateToken(ctx, req, "operator")
	if err != nil {
		t.Fatal(err)
	}
	created.AmountWei.SetInt64(999)
	created.DailyBudgetWei.SetInt64(9999)
	listed, err := s.ListTokens(ctx, true, 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) != 1 || listed[0].AmountWei.String() != "10" || listed[0].DailyBudgetWei.String() != "100" {
		t.Fatalf("returned token mutated catalog without audit: %+v", listed)
	}
	listed[0].AmountWei.SetInt64(777)
	listed[0].DailyBudgetWei.SetInt64(7777)
	again, err := s.ListTokens(ctx, true, 10, 0)
	if err != nil || len(again) != 1 || again[0].AmountWei.String() != "10" || again[0].DailyBudgetWei.String() != "100" {
		t.Fatalf("listed token exposed mutable catalog amount: %+v, %v", again, err)
	}
	if got := len(s.auditLog.Recent(10)); got != 1 {
		t.Fatalf("unexpected audit mutation count %d", got)
	}
}

func TestIter5569RegistrationBudgetCannotChangeThroughInputOrReview(t *testing.T) {
	ctx := context.Background()
	s := NewInMemoryAdminService()
	now := time.Now().UTC()
	reg := domain.FaucetTokenRegistration{ID: "registration5569", TokenID: "token5569", Symbol: "TOK", Name: "Token", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x1111111111111111111111111111111111111111"), OwnerAddress: common.HexToAddress("0x2222222222222222222222222222222222222222"), AmountWei: big.NewInt(15), DailyBudgetWei: big.NewInt(150), Decimals: 18, Status: domain.TokenRegistrationPending, CreatedAt: now, UpdatedAt: now}
	created, err := s.CreatePendingTokenRegistration(ctx, reg)
	if err != nil {
		t.Fatal(err)
	}
	reg.AmountWei.SetInt64(900)
	reg.DailyBudgetWei.SetInt64(9000)
	created.AmountWei.SetInt64(901)
	created.DailyBudgetWei.SetInt64(9001)
	listed, err := s.ListTokenRegistrations(ctx, "pending", 10, 0)
	if err != nil || len(listed) != 1 || listed[0].AmountWei.String() != "15" || listed[0].DailyBudgetWei.String() != "150" {
		t.Fatalf("registration input/output mutates pending record: %+v, %v", listed, err)
	}
	listed[0].AmountWei.SetInt64(902)
	listed[0].DailyBudgetWei.SetInt64(9002)
	reviewed, err := s.ReviewTokenRegistration(ctx, reg.ID, RegistrationReviewRequest{Status: "approved"}, "operator")
	if err != nil {
		t.Fatal(err)
	}
	reviewed.AmountWei.SetInt64(903)
	reviewed.DailyBudgetWei.SetInt64(9003)
	tokens, err := s.ListTokens(ctx, true, 10, 0)
	if err != nil || len(tokens) != 1 || tokens[0].AmountWei.String() != "15" || tokens[0].DailyBudgetWei.String() != "150" {
		t.Fatalf("approved token mutated through pending/review pointer alias: %+v, %v", tokens, err)
	}
}
