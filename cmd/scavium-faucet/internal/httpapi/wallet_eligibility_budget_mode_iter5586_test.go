package httpapi

import (
	"context"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
)

func TestIter5586WalletHTTPBudgetEligibilityBothRoutes(t *testing.T) {
	cfg := config.Defaults()
	cfg.FaucetMode = "active"
	cfg.CooldownSeconds = 0
	cfg.DailyBudgetWei = big.NewInt(41)
	cfg.DefaultTokenID = "native"
	cfg.Tokens = []config.TokenConfig{{ID: "native", Symbol: "SCAV", Type: domain.TokenTypeNative, Decimals: 18, AmountWei: big.NewInt(42), DailyBudgetWei: big.NewInt(41)}}
	store, err := testfixture.Open(t, filepath.Join(t.TempDir(), "wallet-budget.db"))
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer store.Close()
	svc := faucet.NewPersistentReadService(cfg, store, store, store)
	handler := NewHandler(Dependencies{ReadService: svc})
	for _, url := range []string{
		"/api/v1/address/0x52908400098527886E0F7030069857D2E4169EE7/status",
		"/api/v1/faucet/address/0x52908400098527886E0F7030069857D2E4169EE7/eligibility",
	} {
		t.Run(url, func(t *testing.T) {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, url, nil))
			if rec.Code != http.StatusOK {
				t.Fatalf("http %d: %s", rec.Code, rec.Body)
			}
			var status faucet.AddressStatusResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &status); err != nil {
				t.Fatal(err)
			}
			if status.Eligible || status.Reason != "daily_budget_exceeded" || status.DailyBudget == nil || status.DailyBudget.RemainingWei != "41" ||
				len(status.Tokens) != 1 || status.Tokens[0].Eligible || status.Tokens[0].Reason != "daily_budget_exceeded" {
				t.Fatalf("invalid Wallet eligibility contract: %+v", status)
			}
		})
	}
}

func TestIter5587WalletHTTPOperationalModeAndResume(t *testing.T) {
	cfg := config.Defaults()
	cfg.FaucetMode = "active"
	cfg.DailyBudgetWei = big.NewInt(100)
	cfg.DefaultTokenID = "native"
	cfg.Tokens = []config.TokenConfig{{ID: "native", Symbol: "SCAV", Type: domain.TokenTypeNative, Decimals: 18, AmountWei: big.NewInt(42), DailyBudgetWei: big.NewInt(100)}}
	store, err := testfixture.Open(t, filepath.Join(t.TempDir(), "wallet-mode.db"))
	if err != nil {
		t.Fatalf("sqlite: %v", err)
	}
	defer store.Close()
	svc := faucet.NewPersistentReadService(cfg, store, store, store)
	handler := NewHandler(Dependencies{ReadService: svc})
	for _, mode := range []string{"paused", "maintenance", "active"} {
		t.Run(mode, func(t *testing.T) {
			svc.SetFaucetMode(mode)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/faucet/address/0x52908400098527886E0F7030069857D2E4169EE7/eligibility", nil))
			if rec.Code != http.StatusOK {
				t.Fatalf("http %d: %s", rec.Code, rec.Body)
			}
			var status faucet.AddressStatusResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &status); err != nil {
				t.Fatal(err)
			}
			want := mode == "active"
			if status.Eligible != want || len(status.Tokens) != 1 || status.Tokens[0].Eligible != want {
				t.Fatalf("mode %s -> %+v", mode, status)
			}
			if !want && (status.Reason != "faucet_unavailable" || status.Tokens[0].Reason != "faucet_unavailable") {
				t.Fatalf("unexpected mode reason: %+v", status)
			}
		})
	}
	if _, err := svc.Status(context.Background()); err != nil {
		t.Fatalf("status after resume: %v", err)
	}
}
