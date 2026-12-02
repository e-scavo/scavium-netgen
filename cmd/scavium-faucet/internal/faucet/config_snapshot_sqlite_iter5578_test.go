package faucet

import (
	"context"
	"math/big"
	"path/filepath"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestIter5578PersistentClaimKeepsEconomicSnapshotAcrossSQLiteRestart(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "payout.db")
	store := openPersistentTestStore(t, path)
	cfg := persistentTestConfig()
	cfg.AmountWei = big.NewInt(15)
	cfg.DailyBudgetWei = big.NewInt(150)
	cfg.Tokens = []config.TokenConfig{{ID: "asset5578", Symbol: "AST", Type: domain.TokenTypeNative, AmountWei: big.NewInt(15), DailyBudgetWei: big.NewInt(150)}}
	cfg.DefaultTokenID = "asset5578"
	service := newPersistentTestService(t, store, cfg, persistentTestNow())
	cfg.AmountWei.SetInt64(999)
	cfg.DailyBudgetWei.SetInt64(9999)
	cfg.Tokens[0].AmountWei.SetInt64(999)
	cfg.Tokens[0].DailyBudgetWei.SetInt64(9999)
	cfg.Tokens[0].ID = "other"
	created, err := service.CreateClaim(ctx, ClaimRequest{Address: persistentTestAddress(), TokenID: "asset5578", IdempotencyKey: "idempotent5578"})
	if err != nil {
		t.Fatalf("create using original contract: %v", err)
	}
	if created.AmountWei != "15" || created.TokenID != "asset5578" {
		t.Fatalf("claim terms changed: %+v", created)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	reopened := openPersistentTestStore(t, path)
	defer reopened.Close()
	got, err := reopened.GetClaim(ctx, created.ID)
	if err != nil {
		t.Fatalf("read durable claim: %v", err)
	}
	if got.AmountWei == nil || got.AmountWei.Cmp(big.NewInt(15)) != 0 || got.TokenID != "asset5578" {
		t.Fatalf("SQLite persisted mutated payout terms: %+v", got)
	}
}
