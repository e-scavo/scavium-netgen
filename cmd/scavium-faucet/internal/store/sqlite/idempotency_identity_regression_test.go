package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestIdempotencyRejectsDifferentAmountAcrossPaths(t *testing.T) {
	for _, path := range []string{"plain", "daily", "combined"} {
		t.Run(path, func(t *testing.T) {
			store := openTempStore(t)
			defer store.Close()
			ctx := context.Background()
			first := testClaim("amount-original")
			changed := testClaim("amount-changed")
			first.TokenID = "native"
			changed.TokenID = "native"
			changed.AmountWei = new(big.Int).Add(first.AmountWei, big.NewInt(1))
			now := time.Now().UTC()
			create := func(c domain.Claim) error {
				switch path {
				case "plain":
					_, err := store.CreateClaimWithIdempotency(ctx, c, "amount-key")
					return err
				case "daily":
					_, _, _, err := store.CreateClaimWithIdempotencyAndDailyBudgetForToken(ctx, c, "amount-key", c.TokenID, now.Add(-time.Hour), now.Add(time.Hour), nil, []domain.ClaimStatus{domain.ClaimStatusQueued})
					return err
				default:
					_, _, reason, err := store.CreateClaimWithIdempotencyAndBudgets(ctx, c, "amount-key", c.TokenID, now.Add(-time.Hour), now.Add(time.Hour), nil, "", nil, []domain.ClaimStatus{domain.ClaimStatusQueued})
					if reason == "idempotency_key_conflict" {
						return errIdempotencyConflictForTest{}
					}
					return err
				}
			}
			if err := create(first); err != nil {
				t.Fatalf("first claim: %v", err)
			}
			if err := create(changed); err == nil {
				t.Fatal("different amount accepted for existing key")
			}
			if err := create(first); err != nil {
				t.Fatalf("legitimate retry rejected: %v", err)
			}
		})
	}
}

type errIdempotencyConflictForTest struct{}

func (errIdempotencyConflictForTest) Error() string { return "idempotency_key_conflict" }

func TestDailyBudgetRejectsNegativeClaimWithoutBudget(t *testing.T) {
	store := openTempStore(t)
	defer store.Close()
	claim := testClaim("negative-amount")
	claim.AmountWei = big.NewInt(-1)
	now := time.Now().UTC()
	_, _, _, err := store.CreateClaimWithIdempotencyAndDailyBudgetForToken(context.Background(), claim, "negative-key", claim.TokenID, now.Add(-time.Hour), now.Add(time.Hour), nil, []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err == nil {
		t.Fatal("negative claim amount accepted")
	}
	if _, err := store.GetClaim(context.Background(), claim.ID); err == nil {
		t.Fatal("negative claim persisted")
	}
}

func TestPlainIdempotentClaimRejectsNegativeAmount(t *testing.T) {
	store := openTempStore(t)
	defer store.Close()
	claim := testClaim("plain-negative")
	claim.AmountWei = big.NewInt(-1)
	if _, err := store.CreateClaimWithIdempotency(context.Background(), claim, "plain-negative-key"); err == nil {
		t.Fatal("negative amount accepted by plain writer")
	}
	if _, err := store.GetClaim(context.Background(), claim.ID); err == nil {
		t.Fatal("negative amount was persisted")
	}
}

func TestPlainIdempotentClaimConcurrentDifferentIdentity(t *testing.T) {
	store := openTempStore(t)
	defer store.Close()
	ctx := context.Background()
	first := testClaim("plain-concurrent-first")
	second := testClaim("plain-concurrent-second")
	second.AmountWei = new(big.Int).Add(first.AmountWei, big.NewInt(1))
	start := make(chan struct{})
	results := make(chan error, 2)
	for _, claim := range []domain.Claim{first, second} {
		claim := claim
		go func() {
			<-start
			_, err := store.CreateClaimWithIdempotency(ctx, claim, "plain-concurrent-key")
			results <- err
		}()
	}
	close(start)
	a, b := <-results, <-results
	if (a == nil) == (b == nil) {
		t.Fatalf("expected one successful insertion and one conflict; got %v, %v", a, b)
	}
	stored, err := store.GetClaimByIdempotencyKey(ctx, "plain-concurrent-key")
	if err != nil {
		t.Fatal(err)
	}
	if stored.ID != first.ID && stored.ID != second.ID {
		t.Fatalf("unexpected persisted claim %q", stored.ID)
	}
}
