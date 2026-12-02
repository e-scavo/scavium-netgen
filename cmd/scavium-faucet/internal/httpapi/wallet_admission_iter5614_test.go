package httpapi

import (
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
)

func TestIter5614WalletStatusRejectsZeroRecipientAtHTTPBoundary(t *testing.T) {
	h := NewHandler(Dependencies{ReadService: faucet.NewInMemoryReadService(config.Defaults())})
	for _, path := range []string{
		"/api/v1/address/0x0000000000000000000000000000000000000000/status",
		"/api/v1/faucet/address/0x0000000000000000000000000000000000000000/eligibility",
	} {
		t.Run(path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
			if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "invalid_address") {
				t.Fatalf("expected invalid-address HTTP 400, got %d: %s", rec.Code, rec.Body.String())
			}
		})
	}
}

func TestIter5615WalletHTTPExplicitDefaultCannotReroutePayout(t *testing.T) {
	cfg := config.Defaults()
	cfg.DefaultTokenID = "missing"
	cfg.CooldownSeconds = 0
	cfg.Tokens = []config.TokenConfig{{ID: "first", Symbol: "FST", Type: domain.TokenTypeNative, Decimals: 18, AmountWei: big.NewInt(3)}}
	h := NewHandler(Dependencies{ReadService: faucet.NewInMemoryReadService(cfg)})
	addr := "0x52908400098527886E0F7030069857D2E4169EE7"
	status := httptest.NewRecorder()
	h.ServeHTTP(status, httptest.NewRequest(http.MethodGet, "/api/v1/faucet/address/"+addr+"/eligibility", nil))
	var body faucet.AddressStatusResponse
	if status.Code != http.StatusOK || json.Unmarshal(status.Body.Bytes(), &body) != nil || body.Eligible || body.Reason != "invalid_token" {
		t.Fatalf("incorrect invalid default eligibility: %d %s", status.Code, status.Body.String())
	}
	claim := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/claim", strings.NewReader(`{"address":"`+addr+`"}`))
	req.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(claim, req)
	if claim.Code != http.StatusForbidden || !strings.Contains(claim.Body.String(), "claim_rejected") {
		t.Fatalf("misrouted default payout via HTTP: %d %s", claim.Code, claim.Body.String())
	}
}
