package sqlite

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Catalog-aware legacy entry points must not commit an obsolete economic
// snapshot. Replays are checked separately, before snapshot verification.
func TestIter5721LegacyCatalogWritersRejectStalePayout(t *testing.T) {
	for _, writer := range []string{"campaign", "daily"} {
		t.Run(writer, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			token := domain.FaucetTokenCatalogEntry{ID: "dynamic5721", Symbol: "DYN", Name: "Dynamic", Type: domain.TokenTypeNative, AmountWei: big.NewInt(10), Enabled: true, Source: "admin"}
			if _, err := s.CreateFaucetToken(ctx, token); err != nil {
				t.Fatal(err)
			}
			claim := testClaim("legacy5721-" + writer)
			claim.TokenID, claim.TokenSymbol, claim.TokenType, claim.TokenDecimals = token.ID, token.Symbol, token.Type, 0
			claim.AmountWei = big.NewInt(10)
			token.AmountWei = big.NewInt(20)
			if _, err := s.UpdateFaucetToken(ctx, token); err != nil {
				t.Fatal(err)
			}
			now := time.Now().UTC()
			start, end := now.Add(-time.Hour), now.Add(time.Hour)
			key := "legacy5721-" + writer
			if writer == "campaign" {
				created, _, reason, err := s.CreateClaimWithCatalogBudget(ctx, claim, key, token.ID, start, end, nil, "", nil, []domain.ClaimStatus{domain.ClaimStatusQueued}, false)
				if err == nil && reason == "" && created.ID != "" {
					t.Fatalf("stale catalog payout committed: %+v", created)
				}
			} else {
				created, _, _, err := s.CreateClaimWithDailyCatalogBudget(ctx, claim, key, token.ID, start, end, nil, []domain.ClaimStatus{domain.ClaimStatusQueued}, false)
				if err == nil && created.ID != "" {
					t.Fatalf("stale daily catalog payout committed: %+v", created)
				}
			}
			if _, err := s.GetClaim(ctx, claim.ID); !errors.Is(err, domain.ErrNotFound) {
				t.Fatalf("rejected claim persisted: %v", err)
			}
			if _, err := s.GetClaimByIdempotencyKey(ctx, key); !errors.Is(err, domain.ErrNotFound) {
				t.Fatalf("key reserved after rejection: %v", err)
			}
			token.AmountWei = big.NewInt(10)
			if _, err := s.UpdateFaucetToken(ctx, token); err != nil {
				t.Fatal(err)
			}
			if writer == "campaign" {
				created, _, reason, err := s.CreateClaimWithCatalogBudget(ctx, claim, key, token.ID, start, end, nil, "", nil, []domain.ClaimStatus{domain.ClaimStatusQueued}, false)
				if err != nil || reason != "" || created.ID != claim.ID {
					t.Fatalf("corrected catalog payout: %+v %q %v", created, reason, err)
				}
			} else {
				created, _, exceeded, err := s.CreateClaimWithDailyCatalogBudget(ctx, claim, key, token.ID, start, end, nil, []domain.ClaimStatus{domain.ClaimStatusQueued}, false)
				if err != nil || exceeded || created.ID != claim.ID {
					t.Fatalf("corrected daily catalog payout: %+v %v %v", created, exceeded, err)
				}
			}
			token.AmountWei = big.NewInt(30)
			if _, err := s.UpdateFaucetToken(ctx, token); err != nil {
				t.Fatal(err)
			}
			existing, err := s.GetClaimByIdempotencyKey(ctx, key)
			if err != nil || existing.AmountWei.Cmp(big.NewInt(10)) != 0 {
				t.Fatalf("committed identity changed: %+v %v", existing, err)
			}
		})
	}
}
