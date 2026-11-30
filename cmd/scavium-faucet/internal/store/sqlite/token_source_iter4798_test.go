package sqlite

import (
	"context"
	"math/big"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestTokenSource4798ImmutableDirectAndAudited(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	created, err := s.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "source4798", Symbol: "S", Name: "Source", Type: domain.TokenTypeNative, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1), Enabled: true, Source: "wallet_registration"})
	if err != nil {
		t.Fatal(err)
	}
	created.Source = "admin"
	created.Metadata = "direct"
	updated, err := s.UpdateFaucetToken(ctx, created)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Source != "wallet_registration" {
		t.Fatalf("direct update rewrote source: %q", updated.Source)
	}
	updated.Source = "spoofed"
	updated.Metadata = "audited"
	updated, err = s.UpdateFaucetTokenWithAudit(ctx, updated, "operator")
	if err != nil {
		t.Fatal(err)
	}
	if updated.Source != "wallet_registration" || updated.Metadata != "audited" {
		t.Fatalf("audited update lost provenance or metadata: %+v", updated)
	}
}

func TestToken4799DirectUpdateCannotReactivateDisabled(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	created, err := s.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "reactivate4799", Symbol: "S", Name: "Source", Type: domain.TokenTypeNative, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1), Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	if err = s.SetFaucetTokenEnabled(ctx, created.ID, false); err != nil {
		t.Fatal(err)
	}
	created.Enabled = true
	_, err = s.UpdateFaucetToken(ctx, created)
	if err == nil {
		t.Fatal("direct metadata update reactivated disabled token")
	}
	got, err := s.GetFaucetToken(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Enabled {
		t.Fatal("token reactivated")
	}
}

func TestToken4800DisabledMetadataUpdatePreservesRevocation(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	created, err := s.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "disabled4800", Symbol: "S", Name: "Source", Type: domain.TokenTypeNative, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1), Enabled: true, Source: "wallet_registration"})
	if err != nil {
		t.Fatal(err)
	}
	if err = s.SetFaucetTokenEnabled(ctx, created.ID, false); err != nil {
		t.Fatal(err)
	}
	created.Enabled = false
	created.Source = "admin"
	created.Metadata = "safe-disabled-edit"
	got, err := s.UpdateFaucetToken(ctx, created)
	if err != nil {
		t.Fatal(err)
	}
	if got.Enabled || got.Source != "wallet_registration" || got.Metadata != "safe-disabled-edit" {
		t.Fatalf("disabled metadata update violated state: %+v", got)
	}
}
