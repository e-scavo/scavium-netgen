package httpapi

import (
	"bytes"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/captcha"
	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
)

// PX5.2 local integration: browser captcha token -> public HTTPAPI -> trusted
// proxy IP extraction -> persistent claim -> real HTTP verifier form field.
// This does not certify external captcha credentials or deployed proxy routing.
func TestClaimCaptchaTrustedProxyPipeline6431(t *testing.T) {
	cases := []struct {
		name, peer, trusted, xff, wantIP string
	}{
		{"trusted_appended_xff", "127.0.0.1:8000", "127.0.0.1", "192.0.2.77,198.51.100.40", "198.51.100.40"},
		{"untrusted_peer_ignores_xff", "192.0.2.40:9000", "127.0.0.1", "203.0.113.99", "192.0.2.40"},
		{"invalid_xff_ignores_xrealip", "127.0.0.1:8000", "127.0.0.1", "192.0.2.77,not-an-ip", "127.0.0.1"},
		{"trusted_ipv6_proxy", "[::1]:8000", "::1", "2001:db8::23", "2001:db8::23"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			observedIP := ""
			verify := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost || r.ParseForm() != nil {
					t.Errorf("unexpected captcha HTTP request: %s", r.Method)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				if r.FormValue("secret") != "fixture-private-secret" || r.FormValue("response") != "browser-token" {
					t.Errorf("captcha form contract was not preserved")
				}
				observedIP = r.FormValue("remoteip")
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"success":true}`))
			}))
			defer verify.Close()
			store, err := testfixture.Open(t, filepath.Join(t.TempDir(), "claim.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			cfg := config.Config{FaucetMode: "active", DefaultTokenID: "native", Tokens: []config.TokenConfig{{ID: "native", Symbol: "SCAV", Type: domain.TokenTypeNative, Decimals: 18, AmountWei: big.NewInt(4), DailyBudgetWei: big.NewInt(100)}}, DailyBudgetWei: big.NewInt(100), RateLimitIPPerHour: 100, RateLimitAddrPerDay: 100, CooldownSeconds: 3600}
			service := faucet.NewPersistentReadServiceWithClock(cfg, store, store, store, func() time.Time { return time.Now().UTC() })
			service.SetCaptchaVerifier(captcha.NewHTTPVerifier(verify.URL, "fixture-private-secret"))
			payload, err := json.Marshal(map[string]string{"address": "0x1111111111111111111111111111111111111111", "token_id": "native", "captcha_token": "browser-token"})
			if err != nil {
				t.Fatal(err)
			}
			request := httptest.NewRequest(http.MethodPost, "/api/v1/claim", bytes.NewReader(payload))
			request.RemoteAddr = tc.peer
			request.Header.Set("Content-Type", "application/json")
			request.Header.Set("Idempotency-Key", "proof-ip-6431")
			request.Header.Set("X-Forwarded-For", tc.xff)
			request.Header.Set("X-Real-IP", "192.0.2.250")
			record := httptest.NewRecorder()
			NewHandler(Dependencies{ReadService: service, TrustedProxy: tc.trusted}).ServeHTTP(record, request)
			if record.Code != http.StatusAccepted {
				t.Fatalf("captcha-backed claim failed: HTTP %d: %s", record.Code, record.Body.String())
			}
			if observedIP != tc.wantIP {
				t.Fatalf("provider remoteip = %q; want %q", observedIP, tc.wantIP)
			}

		})
	}
}
