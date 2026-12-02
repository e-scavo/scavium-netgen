package httpapi

import (
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
)

func TestIter5663InMemoryAcceptedClaimRateLimitHTTP429AndIdempotentReplay(t *testing.T) {
	cfg := config.Defaults()
	cfg.FaucetMode = "active"
	cfg.CooldownSeconds = 0
	cfg.DailyBudgetWei = nil
	cfg.RateLimitIPPerHour = 0
	cfg.RateLimitAddrPerDay = 1
	cfg.DefaultTokenID = "native"
	cfg.Tokens = []config.TokenConfig{{ID: "native", Symbol: "SCAV", Type: domain.TokenTypeNative, Decimals: 18, AmountWei: big.NewInt(7)}}
	now := time.Date(2026, 12, 1, 16, 0, 0, 0, time.UTC)
	handler := NewHandler(Dependencies{ReadService: faucet.NewInMemoryReadServiceWithClock(cfg, func() time.Time { return now })})
	address := "0x52908400098527886E0F7030069857D2E4169EE7"
	makeClaim := func(key string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/claim", strings.NewReader(`{"address":"`+address+`","token_id":"native"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", key)
		handler.ServeHTTP(w, req)
		return w
	}
	first := makeClaim("rate-http-5663-a")
	if first.Code != http.StatusAccepted {
		t.Fatalf("first accepted claim: %d %s", first.Code, first.Body.String())
	}
	denied := makeClaim("rate-http-5663-b")
	var body struct {
		Code    string         `json:"code"`
		Details map[string]any `json:"details"`
	}
	if err := json.Unmarshal(denied.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if denied.Code != http.StatusTooManyRequests || body.Code != "rate_limited" || body.Details["retry_after_seconds"] != float64(86400) {
		t.Fatalf("expected rate_limited with daily retry metadata, got %d: %s", denied.Code, denied.Body.String())
	}
	replay := makeClaim("rate-http-5663-a")
	var firstClaim, replayClaim faucet.ClaimResponse
	if json.Unmarshal(first.Body.Bytes(), &firstClaim) != nil || json.Unmarshal(replay.Body.Bytes(), &replayClaim) != nil {
		t.Fatalf("could not decode accepted/replayed claims: %s / %s", first.Body.String(), replay.Body.String())
	}
	if replay.Code != http.StatusAccepted || replayClaim.ID != firstClaim.ID {
		t.Fatalf("idempotent replay altered by rate limit: %d %s", replay.Code, replay.Body.String())
	}
	now = now.Add(24 * time.Hour)
	next := makeClaim("rate-http-5663-b")
	if next.Code != http.StatusAccepted {
		t.Fatalf("window expiry did not restore claim admission: %d %s", next.Code, next.Body.String())
	}
}
