package sqlite

import (
	"context"
	"fmt"
	"math/big"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// The persistent and in-memory catalog implementations must paginate the
// same deterministic token ID ordering, regardless of creation timestamps.
func TestListFaucetTokensOrdersByIDBeforePagination(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	for i, id := range []string{"zeta", "alpha", "middle"} {
		_, err := s.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{
			ID: id, Symbol: "TOK", Name: id, Type: domain.TokenTypeNative,
			AmountWei: big.NewInt(1), Enabled: true, Source: "admin",
			CreatedAt: now.Add(time.Duration(i) * time.Minute),
		})
		if err != nil {
			t.Fatalf("create %s: %v", id, err)
		}
	}
	first, err := s.ListFaucetTokens(ctx, true, 2, 0)
	if err != nil {
		t.Fatal(err)
	}
	second, err := s.ListFaucetTokens(ctx, true, 2, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(first) != 2 || first[0].ID != "alpha" || first[1].ID != "middle" || len(second) != 1 || second[0].ID != "zeta" {
		t.Fatalf("unexpected catalog pagination: first=%v second=%v", first, second)
	}
}

func TestListEnabledFaucetTokensReturnsCompleteOrderedSnapshot(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for i := 550; i >= 0; i-- {
		id := fmt.Sprintf("token-%03d", i)
		_, err := s.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{
			ID: id, Symbol: "TOK", Name: id, Type: domain.TokenTypeNative,
			AmountWei: big.NewInt(1), Enabled: i != 200, Source: "admin",
		})
		if err != nil {
			t.Fatalf("create %s: %v", id, err)
		}
	}
	tokens, err := s.ListEnabledFaucetTokens(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(tokens) != 550 {
		t.Fatalf("expected 550 enabled tokens, got %d", len(tokens))
	}
	if tokens[0].ID != "token-000" || tokens[len(tokens)-1].ID != "token-550" {
		t.Fatalf("unexpected bounds: %s ... %s", tokens[0].ID, tokens[len(tokens)-1].ID)
	}
	for i := 1; i < len(tokens); i++ {
		if tokens[i-1].ID >= tokens[i].ID || tokens[i].ID == "token-200" {
			t.Fatalf("unordered or disabled token at %d", i)
		}
	}
}
