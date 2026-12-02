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

func TestIter5675WalletEligibilityBothRoutesShowAddressQuota(t *testing.T) {
	cfg := config.Defaults()
	cfg.FaucetMode = "active"
	cfg.CooldownSeconds = 0
	cfg.DailyBudgetWei = nil
	cfg.RateLimitIPPerHour = 0
	cfg.RateLimitAddrPerDay = 1
	cfg.DefaultTokenID = "native"
	cfg.Tokens = []config.TokenConfig{{ID: "native", Symbol: "SCAV", Type: domain.TokenTypeNative, Decimals: 18, AmountWei: big.NewInt(7)}}
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	svc := faucet.NewInMemoryReadServiceWithClock(cfg, func() time.Time { return now })
	addr := common.HexToAddress("0x52908400098527886E0F7030069857D2E4169EE7")
	if _, err := svc.CreateClaim(context.Background(), faucet.ClaimRequest{Address: addr}); err != nil {
		t.Fatal(err)
	}
	h := NewHandler(Dependencies{ReadService: svc})
	for _, path := range []string{
		"/api/v1/address/" + addr.Hex() + "/status",
		"/api/v1/faucet/address/" + addr.Hex() + "/eligibility",
	} {
		t.Run(path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
			if rec.Code != http.StatusOK {
				t.Fatalf("HTTP %d: %s", rec.Code, rec.Body.String())
			}
			var status faucet.AddressStatusResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &status); err != nil {
				t.Fatal(err)
			}
			if status.Eligible || status.Reason != "rate_limited" || len(status.Tokens) != 1 || status.Tokens[0].Eligible || status.Tokens[0].Reason != "rate_limited" {
				t.Fatalf("public Wallet API contradicted the writer: %+v", status)
			}
		})
	}
}
