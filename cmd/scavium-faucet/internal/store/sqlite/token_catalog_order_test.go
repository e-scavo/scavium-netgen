package sqlite

import (
	"context"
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
