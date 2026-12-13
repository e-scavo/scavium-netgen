package httpapi

import (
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

func TestIter5598WalletRoutesDefaultSummaryAndIndependentToken(t *testing.T) {
	cfg := config.Defaults()
	cfg.FaucetMode = "active"
	cfg.CooldownSeconds = 0
	cfg.DefaultTokenID = "native"
	cfg.DailyBudgetWei = big.NewInt(41)
	cfg.Tokens = []config.TokenConfig{
		{ID: "other", Symbol: "OTHER", Type: domain.TokenTypeNative, Decimals: 18, AmountWei: big.NewInt(5), DailyBudgetWei: big.NewInt(4)},
		{ID: "native", Symbol: "SCAV", Type: domain.TokenTypeNative, Decimals: 18, AmountWei: big.NewInt(42), DailyBudgetWei: big.NewInt(100)},
	}
	store, err := testfixture.Open(t, filepath.Join(t.TempDir(), "wallet-5598.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	svc := faucet.NewPersistentReadService(cfg, store, store, store)
	handler := NewHandler(Dependencies{ReadService: svc})
	for _, path := range []string{
		"/api/v1/address/0x52908400098527886E0F7030069857D2E4169EE7/status",
		"/api/v1/faucet/address/0x52908400098527886E0F7030069857D2E4169EE7/eligibility",
	} {
		t.Run(path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
			if rec.Code != http.StatusOK {
				t.Fatalf("http=%d %s", rec.Code, rec.Body.String())
			}
			var status faucet.AddressStatusResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &status); err != nil {
				t.Fatal(err)
			}
			if !status.Eligible || status.Reason != "eligible" || status.DefaultTokenID != "native" || len(status.Tokens) != 2 || status.Tokens[0].Eligible || !status.Tokens[1].Eligible || status.DailyBudget == nil || status.DailyBudget.RemainingWei != "41" {
				t.Fatalf("HTTP contract disagrees with default writer: %+v, budget=%+v", status, status.DailyBudget)
			}
		})
	}
}
