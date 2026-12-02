package faucet

import (
	"context"
	"math/big"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// The runtime configuration must be a snapshot: changing an input slice or
// big.Int after startup must not silently change a future payout amount.
func TestIter5575FaucetServicesOwnImmutableEconomicConfiguration(t *testing.T) {
	for _, persistent := range []bool{false, true} {
		t.Run(map[bool]string{false: "memory", true: "persistent"}[persistent], func(t *testing.T) {
			cfg := testConfig()
			cfg.AmountWei = big.NewInt(12)
			cfg.DailyBudgetWei = big.NewInt(120)
			cfg.Tokens = []config.TokenConfig{{ID: "asset", Symbol: "AST", Type: domain.TokenTypeNative, AmountWei: big.NewInt(12), DailyBudgetWei: big.NewInt(120)}}
			cfg.DefaultTokenID = "asset"
			var svc ReadService
			if persistent {
				svc = NewPersistentReadService(cfg, nil, nil, nil)
			} else {
				svc = NewInMemoryReadService(cfg)
			}
			cfg.AmountWei.SetInt64(999)
			cfg.DailyBudgetWei.SetInt64(9999)
			cfg.Tokens[0].AmountWei.SetInt64(777)
			cfg.Tokens[0].DailyBudgetWei.SetInt64(7777)
			cfg.Tokens[0].ID = "other"
			got, err := svc.Config(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			if got.AmountWei != "12" || len(got.Tokens) != 1 || got.Tokens[0].ID != "asset" || got.Tokens[0].AmountWei != "12" || got.Tokens[0].DailyBudgetWei != "120" {
				t.Fatalf("economic terms changed outside administrative control: %+v", got)
			}
		})
	}
}
