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
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"

	"github.com/ethereum/go-ethereum/common"
)

func TestIter5637WalletHTTPCooldownHistoricalCreationAcrossBothRoutes(t *testing.T) {
	ctx := context.Background()
	store, err := testfixture.Open(t, filepath.Join(t.TempDir(), "approval-http-5637.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	cfg := config.Defaults()
	cfg.FaucetMode = "active"
	cfg.CooldownSeconds = 600
	cfg.DefaultTokenID = "native"
	cfg.DailyBudgetWei = nil
	cfg.Tokens = []config.TokenConfig{{ID: "native", Symbol: "SCAV", Type: domain.TokenTypeNative, Decimals: 18, AmountWei: big.NewInt(42)}}
	now := time.Now().UTC()
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	addr := common.HexToAddress("0x52908400098527886E0F7030069857D2E4169EE7")
	claim := domain.Claim{ID: "historical-5637", Address: addr, TokenID: "native", TokenSymbol: "SCAV", TokenType: domain.TokenTypeNative, TokenDecimals: 18, AmountWei: big.NewInt(42), Status: domain.ClaimStatusQueued, CreatedAt: now.Add(-48 * time.Hour), UpdatedAt: now.Add(-48 * time.Hour)}
	if _, _, reason, err := store.CreateClaimWithCatalogBudgetAndCooldown(ctx, claim, "history-http-5637", "native", start, start.Add(24*time.Hour), nil, "", nil, []domain.ClaimStatus{domain.ClaimStatusQueued}, true, 600); err != nil || reason != "" {
		t.Fatalf("seed claim: reason=%q err=%v", reason, err)
	}
	svc := faucet.NewPersistentReadService(cfg, store, store, store)
	handler := NewHandler(Dependencies{ReadService: svc})
	for _, url := range []string{
		"/api/v1/address/" + addr.Hex() + "/status",
		"/api/v1/faucet/address/" + addr.Hex() + "/eligibility",
	} {
		t.Run(url, func(t *testing.T) {
			resp := httptest.NewRecorder()
			handler.ServeHTTP(resp, httptest.NewRequest(http.MethodGet, url, nil))
			if resp.Code != http.StatusOK {
				t.Fatalf("HTTP %d: %s", resp.Code, resp.Body.String())
			}
			var status faucet.AddressStatusResponse
			if err := json.Unmarshal(resp.Body.Bytes(), &status); err != nil {
				t.Fatal(err)
			}
			if status.Eligible || status.Reason != "cooldown_active" || status.CooldownRemainingSeconds < 595 || len(status.Tokens) != 1 || status.Tokens[0].Eligible {
				t.Fatalf("HTTP diverges from SQLite approval: %+v", status)
			}
		})
	}
}
