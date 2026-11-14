package faucet

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

type paginatedCatalogClaims struct {
	domain.ClaimStore
	tokens     []domain.FaucetTokenCatalogEntry
	failOffset int
	calls      []int
}

func (s *paginatedCatalogClaims) ListFaucetTokens(_ context.Context, _ bool, limit, offset int) ([]domain.FaucetTokenCatalogEntry, error) {
	s.calls = append(s.calls, offset)
	if offset == s.failOffset {
		return nil, errors.New("catalog page unavailable")
	}
	if offset >= len(s.tokens) {
		return nil, nil
	}
	end := offset + limit
	if end > len(s.tokens) {
		end = len(s.tokens)
	}
	return s.tokens[offset:end], nil
}

func (s *paginatedCatalogClaims) GetFaucetToken(_ context.Context, _ string) (domain.FaucetTokenCatalogEntry, error) {
	return domain.FaucetTokenCatalogEntry{}, domain.ErrNotFound
}

func TestRuntimeTokensReadsBeyondFirstCatalogPage(t *testing.T) {
	catalog := &paginatedCatalogClaims{failOffset: -1}
	for i := 0; i < 501; i++ {
		catalog.tokens = append(catalog.tokens, domain.FaucetTokenCatalogEntry{ID: fmt.Sprintf("token-%03d", i), Enabled: true, AmountWei: big.NewInt(1)})
	}
	service := NewPersistentReadService(config.Config{Symbol: "SCAV", AmountWei: big.NewInt(1)}, catalog, nil, nil)
	tokens, err := service.runtimeTokens(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(tokens) != 502 {
		t.Fatalf("expected native plus 501 dynamic tokens, got %d", len(tokens))
	}
	if tokens[len(tokens)-1].ID != "token-500" {
		t.Fatalf("last token missing: %q", tokens[len(tokens)-1].ID)
	}
	if len(catalog.calls) != 2 || catalog.calls[0] != 0 || catalog.calls[1] != 500 {
		t.Fatalf("unexpected catalog offsets: %v", catalog.calls)
	}
}

func TestRuntimeTokensFailsClosedOnLaterPageError(t *testing.T) {
	catalog := &paginatedCatalogClaims{failOffset: 500}
	for i := 0; i < 500; i++ {
		catalog.tokens = append(catalog.tokens, domain.FaucetTokenCatalogEntry{ID: fmt.Sprintf("token-%03d", i), Enabled: true, AmountWei: big.NewInt(1)})
	}
	service := NewPersistentReadService(config.Config{Symbol: "SCAV", AmountWei: big.NewInt(1)}, catalog, nil, nil)
	if _, err := service.runtimeTokens(context.Background()); err == nil {
		t.Fatal("expected second-page catalog failure to propagate")
	}
}
