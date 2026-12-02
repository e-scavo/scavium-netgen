package httpapi

import (
	"context"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
)

// Both public Wallet endpoints must return a self-consistent snapshot even
// when the injected clock crosses midnight while computing the token list.
func TestIter5649WalletBothHTTPRoutesShareOneUTCDay(t *testing.T) {
	before := time.Date(2026, 12, 1, 23, 59, 59, 0, time.UTC)
	after := before.Add(2 * time.Second)
	now := before.Add(-time.Hour)
	jump := false
	clockReads := 0
	clock := func() time.Time {
		if !jump {
			return now
		}
		clockReads++
		if clockReads == 1 {
			return before
		}
		return after
	}
	cfg := config.Defaults()
	cfg.FaucetMode = "active"
	cfg.CooldownSeconds = 0
	cfg.DefaultTokenID = "native"
	cfg.DailyBudgetWei = big.NewInt(20)
	cfg.Tokens = []config.TokenConfig{
		{ID: "native", Symbol: "SCAV", Type: domain.TokenTypeNative, Decimals: 18, AmountWei: big.NewInt(7), DailyBudgetWei: big.NewInt(10)},
		{ID: "other", Symbol: "OTHER", Type: domain.TokenTypeNative, Decimals: 18, AmountWei: big.NewInt(7), DailyBudgetWei: big.NewInt(10)},
	}
	svc := faucet.NewInMemoryReadServiceWithClock(cfg, clock)
	sender := common.HexToAddress("0x52908400098527886E0F7030069857D2E4169EE7")
	for _, token := range []string{"native", "other"} {
		if _, err := svc.CreateClaim(context.Background(), faucet.ClaimRequest{Address: sender, TokenID: token, IdempotencyKey: "seed-5649-" + token}); err != nil {
			t.Fatalf("seed %s: %v", token, err)
		}
	}
	jump = true
	handler := NewHandler(Dependencies{ReadService: svc})
	for _, path := range []string{
		"/api/v1/address/0x1111111111111111111111111111111111111111/status",
		"/api/v1/faucet/address/0x1111111111111111111111111111111111111111/eligibility",
	} {
		t.Run(path, func(t *testing.T) {
			clockReads = 0
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
			if rec.Code != http.StatusOK {
				t.Fatalf("HTTP %d: %s", rec.Code, rec.Body.String())
			}
			var status faucet.AddressStatusResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &status); err != nil {
				t.Fatal(err)
			}
			if clockReads != 1 {
				t.Fatalf("wallet call used %d inconsistent clock samples", clockReads)
			}
			if status.Eligible || len(status.Tokens) != 2 || status.Tokens[0].Eligible || status.Tokens[1].Eligible || status.DailyBudget == nil || status.DailyBudget.UsedWei != "14" {
				t.Fatalf("HTTP mixed accounting days: %+v", status)
			}
		})
	}
}
