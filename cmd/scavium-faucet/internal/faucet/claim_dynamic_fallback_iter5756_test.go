package faucet

import (
	"context"
	"errors"
	"math/big"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"

	"github.com/ethereum/go-ethereum/common"
)

// A legacy adapter can expose a dynamic catalog plus a generic combined budget
// writer without implementing atomic catalog revalidation. Those two unrelated
// capabilities must not silently authorize dynamic payouts.
type genericCatalogAdapter5756 struct {
	domain.ClaimStore
	db                 *sqlite.Store
	writes             int
	disableBeforeWrite bool
}

func (a *genericCatalogAdapter5756) GetClaimByIdempotencyKey(ctx context.Context, key string) (domain.Claim, error) {
	return a.db.GetClaimByIdempotencyKey(ctx, key)
}
func (a *genericCatalogAdapter5756) CreateClaimWithIdempotency(ctx context.Context, claim domain.Claim, key string) (domain.Claim, error) {
	return a.db.CreateClaimWithIdempotency(ctx, claim, key)
}
func (a *genericCatalogAdapter5756) ListFaucetTokens(ctx context.Context, includeDisabled bool, limit, offset int) ([]domain.FaucetTokenCatalogEntry, error) {
	return a.db.ListFaucetTokens(ctx, includeDisabled, limit, offset)
}
func (a *genericCatalogAdapter5756) GetFaucetToken(ctx context.Context, tokenID string) (domain.FaucetTokenCatalogEntry, error) {
	return a.db.GetFaucetToken(ctx, tokenID)
}
func (a *genericCatalogAdapter5756) DailyClaimAmountWeiForToken(ctx context.Context, tokenID string, start, end time.Time, statuses []domain.ClaimStatus) (*big.Int, error) {
	return a.db.DailyClaimAmountWeiForToken(ctx, tokenID, start, end, statuses)
}
func (a *genericCatalogAdapter5756) CreateClaimWithIdempotencyAndBudgets(ctx context.Context, claim domain.Claim, key, tokenID string, start, end time.Time, dailyBudget *big.Int, campaignID string, campaignBudget *big.Int, statuses []domain.ClaimStatus) (domain.Claim, *big.Int, string, error) {
	a.writes++
	if a.disableBeforeWrite {
		if err := a.db.SetFaucetTokenEnabled(ctx, tokenID, false); err != nil {
			return domain.Claim{}, nil, "", err
		}
	}
	return a.db.CreateClaimWithIdempotencyAndBudgets(ctx, claim, key, tokenID, start, end, dailyBudget, campaignID, campaignBudget, statuses)
}

func TestIter5756GenericBudgetAdapterCannotBypassDynamicCatalogFence(t *testing.T) {
	ctx := context.Background()
	db := openPersistentTestStore(t, "")
	defer db.Close()
	cfg := persistentTestConfig()
	cfg.CooldownSeconds = 0
	cfg.DailyBudgetWei = nil
	now := persistentTestNow()
	token := domain.FaucetTokenCatalogEntry{ID: "dynamic5756", Symbol: "DYN", Name: "dynamic5756", Type: domain.TokenTypeERC20,
		Address: common.HexToAddress("0x5555555555555555555555555555555555555555"), Decimals: 18,
		AmountWei: big.NewInt(42), DailyBudgetWei: big.NewInt(100), Enabled: true,
		Source: "admin", CreatedAt: now, UpdatedAt: now}
	if _, err := db.CreateFaucetToken(ctx, token); err != nil {
		t.Fatal(err)
	}
	svc := newPersistentTestService(t, db, cfg, now)
	svc.rateLimiter = nil
	// Deliberately hide the catalog-aware transaction methods while keeping
	// the catalog reader and generic combined-budget writer available.
	legacy := &genericCatalogAdapter5756{ClaimStore: db, db: db, disableBeforeWrite: true}
	svc.claims = legacy
	_, err := svc.CreateClaim(ctx, ClaimRequest{Address: persistentTestAddress(), TokenID: token.ID, IdempotencyKey: "dyn5756"})
	if err == nil || !strings.Contains(err.Error(), "atomic dynamic token validation unavailable") {
		t.Fatalf("unfenced generic writer accepted dynamic claim: %v", err)
	}
	if legacy.writes != 0 {
		t.Fatalf("unsafe generic writer called %d times", legacy.writes)
	}
	if _, err := db.GetClaimByIdempotencyKey(ctx, "dyn5756"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("unfenced dynamic path persisted idempotency: %v", err)
	}
}

func TestIter5757GenericBudgetAdapterStillSupportsStaticTokens(t *testing.T) {
	db := openPersistentTestStore(t, "")
	defer db.Close()
	cfg := persistentTestConfig()
	cfg.CooldownSeconds = 0
	cfg.DailyBudgetWei = big.NewInt(400)
	svc := newPersistentTestService(t, db, cfg, persistentTestNow())
	svc.rateLimiter = nil
	legacy := &genericCatalogAdapter5756{ClaimStore: db, db: db}
	svc.claims = legacy
	created, err := svc.CreateClaim(context.Background(), ClaimRequest{Address: persistentTestAddress(), IdempotencyKey: "static5757"})
	if err != nil || created.ID == "" || legacy.writes != 1 {
		t.Fatalf("static compatibility broken: claim=%+v writes=%d err=%v", created, legacy.writes, err)
	}
	replay, err := svc.CreateClaim(context.Background(), ClaimRequest{Address: persistentTestAddress(), IdempotencyKey: "static5757"})
	if err != nil || replay.ID != created.ID || legacy.writes != 1 {
		t.Fatalf("static replay broken: claim=%+v writes=%d err=%v", replay, legacy.writes, err)
	}
}
