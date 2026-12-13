package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"

	"github.com/ethereum/go-ethereum/common"
)

func TestIter5715WalletHTTPReadOnlyDurableAddressRateLimit(t *testing.T) {
	store, err := testfixture.Open(t, filepath.Join(t.TempDir(), "wallet-rate-5715.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	cfg := config.Defaults()
	cfg.FaucetMode = "active"
	cfg.CooldownSeconds = 0
	cfg.DailyBudgetWei = nil
	cfg.RateLimitIPPerHour = 0
	cfg.RateLimitAddrPerDay = 1
	addr := common.HexToAddress("0x52908400098527886E0F7030069857D2E4169EE7")
	svc := faucet.NewPersistentReadService(cfg, store, store, store)
	if _, err := svc.CreateClaim(context.Background(), faucet.ClaimRequest{Address: addr, IdempotencyKey: "wallet-rate-5715"}); err != nil {
		t.Fatalf("first claim: %v", err)
	}
	h := NewHandler(Dependencies{ReadService: svc})
	for _, path := range []string{"/api/v1/address/" + addr.Hex() + "/status", "/api/v1/faucet/address/" + addr.Hex() + "/eligibility"} {
		for i := 0; i < 2; i++ {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
			if w.Code != http.StatusOK {
				t.Fatalf("%s HTTP %d: %s", path, w.Code, w.Body.String())
			}
			var st faucet.AddressStatusResponse
			if err := json.Unmarshal(w.Body.Bytes(), &st); err != nil {
				t.Fatal(err)
			}
			if st.Eligible || st.Reason != "rate_limited" || st.NextEligibleTime == "" {
				t.Fatalf("%s: %+v", path, st)
			}
		}
	}
}
