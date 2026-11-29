package sqlite

import (
	"context"
	"math/big"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestToken4528DirectCatalogRejectsNonCanonicalIDs(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	token := domain.FaucetTokenCatalogEntry{ID: " direct4528 ", Symbol: "TOK", Name: "Token", Type: domain.TokenTypeNative, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(0)}
	if _, err := s.CreateFaucetToken(ctx, token); err == nil {
		t.Fatal("direct create accepted noncanonical ID")
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM faucet_tokens WHERE id='direct4528'`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("create side effect %d: %v", count, err)
	}
	token.ID = "direct4528"
	if _, err := s.CreateFaucetToken(ctx, token); err != nil {
		t.Fatal(err)
	}
	token.ID = " direct4528 "
	token.Name = "Unwanted"
	if _, err := s.UpdateFaucetToken(ctx, token); err == nil {
		t.Fatal("direct update accepted noncanonical ID")
	}
	saved, err := s.GetFaucetToken(ctx, "direct4528")
	if err != nil || saved.Name != "Token" {
		t.Fatalf("unexpected update: %+v %v", saved, err)
	}
	token.ID = "direct4528"
	if _, err := s.UpdateFaucetToken(ctx, token); err != nil {
		t.Fatalf("valid direct update: %v", err)
	}
}
