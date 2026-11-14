package admin

import (
	"context"
	"math"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A large offset must return an empty page, not overflow offset+limit or panic.
func TestInMemoryListTokensLargeOffset(t *testing.T) {
	s := &InMemoryAdminService{dynamicTokens: map[string]domain.FaucetTokenCatalogEntry{
		"a": {ID: "a", Enabled: true},
		"b": {ID: "b", Enabled: true},
	}}
	for _, offset := range []int{2, math.MaxInt - 1, math.MaxInt} {
		tokens, err := s.ListTokens(context.Background(), true, 500, offset)
		if err != nil {
			t.Fatalf("offset %d: %v", offset, err)
		}
		if len(tokens) != 0 {
			t.Fatalf("offset %d: expected empty page, got %d", offset, len(tokens))
		}
	}
	tokens, err := s.ListTokens(context.Background(), true, 1, 1)
	if err != nil || len(tokens) != 1 || tokens[0].ID != "b" {
		t.Fatalf("ordinary pagination changed: tokens=%v err=%v", tokens, err)
	}
}
