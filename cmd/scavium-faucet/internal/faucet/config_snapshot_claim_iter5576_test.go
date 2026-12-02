package faucet

import (
	"context"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestIter5576ClaimUsesOriginalTermsAfterCallerMutatesConfig(t *testing.T) {
	cfg := testConfig()
	cfg.AmountWei = big.NewInt(15)
	cfg.DailyBudgetWei = big.NewInt(150)
	cfg.Tokens = []config.TokenConfig{{ID: "asset5576", Symbol: "AST", Type: domain.TokenTypeNative, AmountWei: big.NewInt(15), DailyBudgetWei: big.NewInt(150)}}
	cfg.DefaultTokenID = "asset5576"
	svc := NewInMemoryReadService(cfg)
	// The caller still owns cfg and must not own the active faucet's economics.
	cfg.Tokens[0].AmountWei.SetInt64(999)
	cfg.Tokens[0].DailyBudgetWei.SetInt64(0)
	cfg.AmountWei.SetInt64(999)
	cfg.Tokens[0].ID = "different"
	address := common.HexToAddress("0x1111111111111111111111111111111111111111")
	created, err := svc.CreateClaim(context.Background(), ClaimRequest{Address: address, TokenID: "asset5576", IdempotencyKey: "claim5576"})
	if err != nil {
		t.Fatalf("valid original claim rejected after external cfg mutation: %v", err)
	}
	if created.AmountWei != "15" || created.TokenID != "asset5576" {
		t.Fatalf("external config mutated payout: %+v", created)
	}
	got, ok, err := svc.GetClaim(context.Background(), created.ID)
	if err != nil || !ok || got.AmountWei != "15" || got.TokenID != "asset5576" {
		t.Fatalf("persisted in-memory economics changed: %+v / %v", got, err)
	}
	replay, err := svc.CreateClaim(context.Background(), ClaimRequest{Address: address, TokenID: "asset5576", IdempotencyKey: "claim5576"})
	if err != nil || replay.ID != created.ID || replay.AmountWei != "15" {
		t.Fatalf("replay changed committed economics: %+v / %v", replay, err)
	}
}
