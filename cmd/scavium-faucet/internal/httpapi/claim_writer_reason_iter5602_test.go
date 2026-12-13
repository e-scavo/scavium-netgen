package httpapi

import (
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
)

func TestIter5602HTTPTimestampWriterRejectionIsNotRateOrQuota(t *testing.T) {
	cfg := config.Defaults()
	cfg.FaucetMode = "active"
	cfg.CooldownSeconds = 0
	cfg.DailyBudgetWei = big.NewInt(100)
	store, err := testfixture.Open(t, filepath.Join(t.TempDir(), "writer5602.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	svc := faucet.NewPersistentReadServiceWithClock(cfg, store, store, store, func() time.Time { return time.Now().UTC().Add(2 * time.Minute) })
	handler := NewHandler(Dependencies{ReadService: svc})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/claim", strings.NewReader(`{"address":"0x52908400098527886E0F7030069857D2E4169EE7"}`))
	req.Header.Set("Content-Type", "application/json")
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("writer timestamp rejection should be 403 not 429: code=%d body=%s", rec.Code, rec.Body.String())
	}
	var body struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Code != "claim_rejected" || strings.Contains(rec.Body.String(), "daily_budget_exceeded") {
		t.Fatalf("HTTP mislabels invalid writer timestamp as depleted quota: %s", rec.Body.String())
	}
}
