package faucet

import (
	"context"
	"errors"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
)

// PX5.2 contract: remaining quota is not a usable claim when the *next*
// configured payout is larger than the remainder. Equality is affordable.
func TestIter5581InMemoryEligibilityChecksNextPayout(t *testing.T) {
	for _, tc := range []struct {
		name         string
		budget       int64
		wantEligible bool
	}{
		{"insufficient", 41, false},
		{"exact", 42, true},
		{"surplus", 43, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := testConfig()
			cfg.CooldownSeconds = 0
			cfg.DailyBudgetWei = big.NewInt(tc.budget)
			cfg.Tokens = []config.TokenConfig{{ID: "native", Symbol: "SCAV", Type: domain.TokenTypeNative, Decimals: 18, AmountWei: big.NewInt(42), DailyBudgetWei: big.NewInt(tc.budget)}}
			service := NewInMemoryReadService(cfg)
			status, err := service.AddressStatus(context.Background(), common.HexToAddress("0x52908400098527886E0F7030069857D2E4169EE7"))
			if err != nil {
				t.Fatalf("address status: %v", err)
			}
			if status.Eligible != tc.wantEligible || len(status.Tokens) != 1 || status.Tokens[0].Eligible != tc.wantEligible {
				t.Fatalf("budget=%d: global=%v reason=%s tokens=%+v, want eligible=%v", tc.budget, status.Eligible, status.Reason, status.Tokens, tc.wantEligible)
			}
			if !tc.wantEligible && (status.Reason != "daily_budget_exceeded" || status.Tokens[0].Reason != "daily_budget_exceeded") {
				t.Fatalf("expected daily budget reason, got %+v", status)
			}
		})
	}
}

func TestIter5582SQLiteEligibilityTracksPartialRemainingAcrossRestart(t *testing.T) {
	for _, tc := range []struct {
		name         string
		cap          int64
		wantEligible bool
	}{
		{"insufficient_after_payout", 80, false},
		{"exact_after_payout", 84, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "partial-budget.db")
			cfg := persistentTestConfig()
			cfg.CooldownSeconds = 0
			cfg.DailyBudgetWei = big.NewInt(tc.cap)
			cfg.Tokens = []config.TokenConfig{{ID: "native", Symbol: "SCAV", Type: domain.TokenTypeNative, Decimals: 18, AmountWei: big.NewInt(42), DailyBudgetWei: big.NewInt(tc.cap)}}
			// Iter5604: both the seed and attempted next payout must be
			// at or before wall time. A future artificial clock is rejected
			// by the durable writer for timestamp integrity before quota.
			now := persistentTestNow().Add(-3 * time.Second)
			first := openPersistentTestStore(t, path)
			service := newPersistentTestService(t, first, cfg, now)
			_, err := service.CreateClaim(context.Background(), ClaimRequest{Address: persistentTestAddress(), TokenID: "native"})
			if err != nil {
				first.Close()
				t.Fatalf("seed first claim: %v", err)
			}
			if err := first.Close(); err != nil {
				t.Fatalf("close: %v", err)
			}
			reopened := openPersistentTestStore(t, path)
			defer reopened.Close()
			next := newPersistentTestService(t, reopened, cfg, now.Add(time.Second))
			other := common.HexToAddress("0x1111111111111111111111111111111111111111")
			status, err := next.AddressStatus(context.Background(), other)
			if err != nil {
				t.Fatalf("read after restart: %v", err)
			}
			if status.DailyBudget == nil || status.DailyBudget.RemainingWei != big.NewInt(tc.cap-42).String() {
				t.Fatalf("unexpected remaining quota: %+v", status.DailyBudget)
			}
			if status.Eligible != tc.wantEligible || len(status.Tokens) != 1 || status.Tokens[0].Eligible != tc.wantEligible {
				t.Fatalf("cap=%d global=%v reason=%s tokens=%+v, want %v", tc.cap, status.Eligible, status.Reason, status.Tokens, tc.wantEligible)
			}
			if !tc.wantEligible {
				if status.Reason != "daily_budget_exceeded" || status.Tokens[0].Reason != "daily_budget_exceeded" {
					t.Fatalf("bad rejection reason: %+v", status)
				}
				_, err = next.CreateClaim(context.Background(), ClaimRequest{Address: other, TokenID: "native"})
				if !errors.Is(err, ErrDailyBudgetExceeded) {
					t.Fatalf("real writer must deny claim: %v", err)
				}
			}
		})
	}
}

func TestIter5583SQLiteRuntimePolicyAmountAwareEligibility(t *testing.T) {
	store := openPersistentTestStore(t, "")
	defer store.Close()
	cfg := persistentTestConfig()
	cfg.CooldownSeconds = 0
	cfg.DailyBudgetWei = big.NewInt(100)
	cfg.Tokens = []config.TokenConfig{{ID: "native", Symbol: "SCAV", Type: domain.TokenTypeNative, Decimals: 18, AmountWei: big.NewInt(42), DailyBudgetWei: big.NewInt(100)}}
	if err := store.SetRuntimePolicy(context.Background(), domain.RuntimePolicy{DailyBudgetWei: big.NewInt(41), TokenDailyBudgetWei: map[string]*big.Int{"native": big.NewInt(41)}}); err != nil {
		t.Fatalf("runtime policy: %v", err)
	}
	service := newPersistentTestService(t, store, cfg, persistentTestNow())
	status, err := service.AddressStatus(context.Background(), persistentTestAddress())
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	if status.DailyBudget == nil || status.DailyBudget.RemainingWei != "41" || status.Eligible || len(status.Tokens) != 1 || status.Tokens[0].Eligible {
		t.Fatalf("runtime policy quota below payout advertised eligible: %+v", status)
	}
	_, err = service.CreateClaim(context.Background(), ClaimRequest{Address: persistentTestAddress(), TokenID: "native"})
	if !errors.Is(err, ErrDailyBudgetExceeded) {
		t.Fatalf("writer should reject the advertised insufficient quota: %v", err)
	}
}

// Separate per-asset quotas need to be evaluated against each asset's own
// amount; a small eligible token must not mask a larger unaffordable payout.
func TestIter5584InMemoryTokenScopedPayoutEligibility(t *testing.T) {
	cfg := testConfig()
	cfg.CooldownSeconds = 0
	cfg.DailyBudgetWei = nil
	cfg.Tokens = []config.TokenConfig{
		{ID: "native", Symbol: "SCAV", Type: domain.TokenTypeNative, Decimals: 18, AmountWei: big.NewInt(42), DailyBudgetWei: big.NewInt(41)},
		{ID: "small", Symbol: "SMALL", Type: domain.TokenTypeNative, Decimals: 18, AmountWei: big.NewInt(5), DailyBudgetWei: big.NewInt(6)},
	}
	service := NewInMemoryReadService(cfg)
	status, err := service.AddressStatus(context.Background(), persistentTestAddress())
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	if len(status.Tokens) != 2 || status.Tokens[0].Eligible || !status.Tokens[1].Eligible || status.Eligible {
		t.Fatalf("expected independent per-token affordability: %+v", status)
	}
}

// PX5.2: an operator pause is a decisive intake gate. A Wallet should not
// attempt a claim solely because quota and cooldown remain available.
func TestIter5585SQLiteEligibilityTracksOperationalMode(t *testing.T) {
	store := openPersistentTestStore(t, "")
	defer store.Close()
	cfg := persistentTestConfig()
	cfg.CooldownSeconds = 0
	service := newPersistentTestService(t, store, cfg, persistentTestNow())
	ctx := context.Background()
	for _, mode := range []string{"paused", "maintenance", "active"} {
		t.Run(mode, func(t *testing.T) {
			service.SetFaucetMode(mode)
			status, err := service.AddressStatus(ctx, persistentTestAddress())
			if err != nil {
				t.Fatalf("address status: %v", err)
			}
			operational, err := service.Status(ctx)
			if err != nil {
				t.Fatalf("operational status: %v", err)
			}
			wantEligible := mode == "active"
			if (operational.Status == domain.FaucetStatusActive) != wantEligible {
				t.Fatalf("bad test fixture: mode=%s status=%s", mode, operational.Status)
			}
			if status.Eligible != wantEligible || len(status.Tokens) == 0 || status.Tokens[0].Eligible != wantEligible {
				t.Fatalf("operational mode %s reports claim eligibility %+v", mode, status)
			}
			if !wantEligible {
				if status.Reason != "faucet_unavailable" || status.Tokens[0].Reason != "faucet_unavailable" {
					t.Fatalf("unexpected mode reason: %+v", status)
				}
				_, err := service.CreateClaim(ctx, ClaimRequest{Address: persistentTestAddress()})
				if !errors.Is(err, ErrFaucetUnavailable) {
					t.Fatalf("mode %s must block real writer: %v", mode, err)
				}
			}
		})
	}
}

// A runtime-enabled catalog token has a different payout amount and cap from
// the default asset. Read the actual SQLite catalog and keep the eligibility
// decision aligned with its durable budget writer.
func TestIter5588SQLiteDynamicCatalogEligibilityUsesOwnPayout(t *testing.T) {
	ctx := context.Background()
	store := openPersistentTestStore(t, "")
	defer store.Close()
	cfg := persistentTestConfig()
	cfg.DailyBudgetWei = nil
	cfg.CooldownSeconds = 0
	now := persistentTestNow()
	_, err := store.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{
		ID: "wallet-dynamic", Symbol: "WLT", Name: "Wallet dynamic", Type: domain.TokenTypeERC20,
		Address:  common.HexToAddress("0x4444444444444444444444444444444444444444"),
		Decimals: 18, AmountWei: big.NewInt(42), DailyBudgetWei: big.NewInt(41),
		Enabled: true, Source: "admin", CreatedAt: now, UpdatedAt: now,
	})
	if err != nil {
		t.Fatalf("register dynamic token: %v", err)
	}
	service := newPersistentTestService(t, store, cfg, now)
	status, err := service.AddressStatus(ctx, persistentTestAddress())
	if err != nil {
		t.Fatalf("dynamic status: %v", err)
	}
	var dynamic *TokenStatus
	for i := range status.Tokens {
		if status.Tokens[i].TokenID == "wallet-dynamic" {
			dynamic = &status.Tokens[i]
			break
		}
	}
	if dynamic == nil || dynamic.Eligible || dynamic.Reason != "daily_budget_exceeded" || dynamic.AmountWei != "42" || dynamic.DailyBudget == nil || dynamic.DailyBudget.RemainingWei != "41" {
		t.Fatalf("dynamic wallet status mismatches next payout: %+v", status.Tokens)
	}
	_, err = service.CreateClaim(ctx, ClaimRequest{Address: persistentTestAddress(), TokenID: "wallet-dynamic"})
	if !errors.Is(err, ErrDailyBudgetExceeded) {
		t.Fatalf("writer should reject insufficient dynamic quota: %v", err)
	}
}

// Partial quota must expire at the UTC accounting boundary; the public Wallet
// status must recover after restart without fabricating a future writer time.
func TestIter5589SQLitePartialBudgetEligibilityResetsAtUTCMidnight(t *testing.T) {
	path := filepath.Join(t.TempDir(), "daily-reset.db")
	cfg := persistentTestConfig()
	cfg.CooldownSeconds = 0
	cfg.DailyBudgetWei = big.NewInt(80)
	cfg.Tokens = []config.TokenConfig{{ID: "native", Symbol: "SCAV", Type: domain.TokenTypeNative, Decimals: 18, AmountWei: big.NewInt(42), DailyBudgetWei: big.NewInt(80)}}
	firstDay := persistentTestNow() // the durable writer rejects backdated claim timestamps
	first := openPersistentTestStore(t, path)
	initial := newPersistentTestService(t, first, cfg, firstDay)
	if _, err := initial.CreateClaim(context.Background(), ClaimRequest{Address: persistentTestAddress(), TokenID: "native"}); err != nil {
		first.Close()
		t.Fatalf("first claim: %v", err)
	}
	other := persistentSecondTestAddress()
	before, err := initial.AddressStatus(context.Background(), other)
	if err != nil {
		first.Close()
		t.Fatalf("before midnight: %v", err)
	}
	if before.Eligible || before.DailyBudget == nil || before.DailyBudget.RemainingWei != "38" {
		first.Close()
		t.Fatalf("before midnight should deny: %+v", before)
	}
	if err := first.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	reopened := openPersistentTestStore(t, path)
	defer reopened.Close()
	nextDay := newPersistentTestService(t, reopened, cfg, firstDay.Add(24*time.Hour))
	after, err := nextDay.AddressStatus(context.Background(), other)
	if err != nil {
		t.Fatalf("after midnight: %v", err)
	}
	if !after.Eligible || after.DailyBudget == nil || after.DailyBudget.RemainingWei != "80" || len(after.Tokens) != 1 || !after.Tokens[0].Eligible {
		t.Fatalf("next UTC day quota should be usable: %+v", after)
	}
}
