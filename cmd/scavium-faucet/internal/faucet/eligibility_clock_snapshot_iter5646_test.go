package faucet

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func snapshotConfig5646() config.Config {
	cfg := persistentTestConfig()
	cfg.CooldownSeconds = 0
	cfg.DailyBudgetWei = big.NewInt(10)
	cfg.DefaultTokenID = "native"
	cfg.Tokens = []config.TokenConfig{
		{ID: "native", Symbol: "SCAV", Type: domain.TokenTypeNative, Decimals: 18, AmountWei: big.NewInt(7), DailyBudgetWei: big.NewInt(10)},
		{ID: "other", Symbol: "OTHER", Type: domain.TokenTypeNative, Decimals: 18, AmountWei: big.NewInt(7), DailyBudgetWei: big.NewInt(10)},
	}
	return cfg
}

func midnightClock5646(first, second time.Time) (func() time.Time, *int) {
	calls := new(int)
	return func() time.Time {
		(*calls)++
		if *calls == 1 {
			return first
		}
		return second
	}, calls
}

func TestIter5646InMemoryWalletEligibilityUsesOneAccountingDay(t *testing.T) {
	before := time.Date(2026, 12, 1, 23, 59, 59, 0, time.UTC)
	after := before.Add(2 * time.Second)
	now, calls := midnightClock5646(before, after)
	svc := NewInMemoryReadServiceWithClock(snapshotConfig5646(), now)
	addr := persistentTestAddress()
	for _, token := range []string{"native", "other"} {
		id := "snapshot-5646-" + token
		svc.claimsByID[id] = domain.Claim{ID: id, Address: addr, TokenID: token, Status: domain.ClaimStatusQueued, AmountWei: big.NewInt(7), CreatedAt: before.Add(-time.Hour), UpdatedAt: before.Add(-time.Hour)}
	}
	// Both token usage views and the aggregate belong to the same UTC day.
	result, err := svc.AddressStatus(context.Background(), addr)
	if err != nil {
		t.Fatal(err)
	}
	if *calls != 1 {
		t.Fatalf("one status call made %d clock reads", *calls)
	}
	if result.Eligible || len(result.Tokens) != 2 || result.Tokens[0].Eligible || result.Tokens[1].Eligible || result.DailyBudget == nil || result.DailyBudget.UsedWei != "14" {
		t.Fatalf("mixed UTC accounting windows: %+v", result)
	}
}

type budgetWindowSpy5647 struct {
	domain.ClaimStore
	windows []time.Time
	before  time.Time
}

func (s *budgetWindowSpy5647) record(start time.Time) (*big.Int, error) {
	s.windows = append(s.windows, start)
	if start.Equal(s.before) {
		return big.NewInt(9), nil
	}
	return big.NewInt(0), nil
}
func (s *budgetWindowSpy5647) DailyClaimAmountWei(_ context.Context, start, _ time.Time, _ []domain.ClaimStatus) (*big.Int, error) {
	return s.record(start)
}
func (s *budgetWindowSpy5647) DailyClaimAmountWeiForToken(_ context.Context, _ string, start, _ time.Time, _ []domain.ClaimStatus) (*big.Int, error) {
	return s.record(start)
}

func TestIter5647PersistentWalletEligibilityUsesOneAccountingDay(t *testing.T) {
	before := time.Date(2026, 12, 1, 23, 59, 59, 0, time.UTC)
	after := before.Add(2 * time.Second)
	now, calls := midnightClock5646(before, after)
	spy := &budgetWindowSpy5647{before: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)}
	svc := NewPersistentReadServiceWithClock(snapshotConfig5646(), spy, nil, nil, now)
	result, err := svc.AddressStatus(context.Background(), common.HexToAddress("0x1111111111111111111111111111111111111111"))
	if err != nil {
		t.Fatal(err)
	}
	if *calls != 1 {
		t.Fatalf("one status call made %d clock reads", *calls)
	}
	if result.Eligible || len(result.Tokens) != 2 || result.Tokens[0].Eligible || result.Tokens[1].Eligible || result.DailyBudget == nil || result.DailyBudget.UsedWei != "9" {
		t.Fatalf("mixed budget windows: %+v", result)
	}
	if len(spy.windows) != 3 {
		t.Fatalf("unexpected queries: %d", len(spy.windows))
	}
	for _, window := range spy.windows {
		if !window.Equal(spy.before) {
			t.Fatalf("mixed accounting day: %s vs %s", window, spy.before)
		}
	}
}

// A claimed payout can be in cooldown while its token is also out of budget.
// Both values must be evaluated at the same instant, not at different sides
// of the UTC day boundary.
type cooldownBudgetSpy5651 struct {
	*budgetWindowSpy5647
	last domain.Claim
}

func (s *cooldownBudgetSpy5651) LastClaimByAddressAndToken(_ context.Context, address common.Address, token string) (domain.Claim, error) {
	if token == s.last.TokenID && address == s.last.Address {
		return s.last, nil
	}
	return domain.Claim{}, domain.ErrNotFound
}

func TestIter5651PersistentWalletCooldownAndBudgetShareClock(t *testing.T) {
	before := time.Date(2026, 12, 1, 23, 59, 59, 0, time.UTC)
	after := before.Add(2 * time.Second)
	now, calls := midnightClock5646(before, after)
	cfg := snapshotConfig5646()
	cfg.CooldownSeconds = 2
	addr := persistentTestAddress()
	spy := &cooldownBudgetSpy5651{
		budgetWindowSpy5647: &budgetWindowSpy5647{before: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)},
		last:                domain.Claim{ID: "cooldown-5651", Address: addr, TokenID: "native", CreatedAt: before.Add(-time.Second)},
	}
	svc := NewPersistentReadServiceWithClock(cfg, spy, nil, nil, now)
	status, err := svc.AddressStatus(context.Background(), addr)
	if err != nil {
		t.Fatal(err)
	}
	if *calls != 1 || len(status.Tokens) != 2 || status.Tokens[0].CooldownRemainingSeconds != 1 || status.Tokens[0].DailyBudget.UsedWei != "9" || status.Tokens[0].Eligible || status.Tokens[1].DailyBudget.UsedWei != "9" {
		t.Fatalf("cooldown and budget crossed inconsistent clock samples: calls=%d status=%+v", *calls, status)
	}
}

func TestIter5650StandaloneCooldownSkipsClockWhenNoDecisionNeedsIt(t *testing.T) {
	clockReads := 0
	now := func() time.Time { clockReads++; return time.Now().UTC() }
	cfg := snapshotConfig5646()
	cfg.CooldownSeconds = 0
	svc := NewPersistentReadServiceWithClock(cfg, nil, nil, nil, now)
	remain, _, err := svc.cooldown(context.Background(), persistentTestAddress(), "native")
	if err != nil || remain != 0 || clockReads != 0 {
		t.Fatalf("disabled cooldown clock=%d remaining=%d err=%v", clockReads, remain, err)
	}
	cfg.CooldownSeconds = 600
	store := openPersistentTestStore(t, "")
	defer store.Close()
	svc = NewPersistentReadServiceWithClock(cfg, store, nil, nil, now)
	remain, _, err = svc.cooldown(context.Background(), persistentTestAddress(), "native")
	if err != nil || remain != 0 || clockReads != 0 {
		t.Fatalf("empty cooldown clock=%d remaining=%d err=%v", clockReads, remain, err)
	}
}
