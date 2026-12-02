package sqlite

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A preflight payout snapshot must not survive an admin edit to the enabled
// dynamic token's amount or economic identity before the atomic writer begins.
func TestIter5706DynamicCatalogSnapshotCannotBecomeStale(t *testing.T) {
	for _, field := range []string{"amount_wei", "symbol", "decimals"} {
		t.Run(field, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			token := domain.FaucetTokenCatalogEntry{ID: "dynamic5706", Symbol: "DYN", Name: "Dynamic", Type: domain.TokenTypeNative, AmountWei: big.NewInt(10), Enabled: true, Source: "admin"}
			if _, err := s.CreateFaucetToken(ctx, token); err != nil {
				t.Fatal(err)
			}
			claim := testClaim("stale5706-" + field)
			claim.TokenID = token.ID
			claim.TokenSymbol = token.Symbol
			claim.TokenType = token.Type
			claim.AmountWei = big.NewInt(10)
			claim.TokenDecimals = 0
			// The update is committed after preflight but before the claim writer.
			switch field {
			case "amount_wei":
				token.AmountWei = big.NewInt(20)
			case "symbol":
				token.Symbol = "NEW"
			case "decimals":
				token.Decimals = 1
			}
			if _, err := s.UpdateFaucetToken(ctx, token); err != nil {
				t.Fatal(err)
			}
			now := time.Now().UTC()
			created, _, reason, err := s.CreateClaimWithCatalogBudgetAndCooldown(ctx, claim, "key5706-"+field, token.ID, now.Add(-time.Hour), now.Add(time.Hour), nil, "", nil, []domain.ClaimStatus{domain.ClaimStatusQueued}, false, 0)
			if err == nil && reason == "" && created.ID != "" {
				t.Fatalf("stale dynamic payout admitted after %s mutation: %+v", field, created)
			}
			if _, err := s.GetClaim(ctx, claim.ID); !errors.Is(err, domain.ErrNotFound) {
				t.Fatalf("failed admission persisted claim: %v", err)
			}
			if _, err := s.GetClaimByIdempotencyKey(ctx, "key5706-"+field); !errors.Is(err, domain.ErrNotFound) {
				t.Fatalf("failed admission reserved key: %v", err)
			}
		})
	}
}
