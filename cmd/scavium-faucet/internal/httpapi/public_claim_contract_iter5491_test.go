package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
)

// A public claim must never echo free-form explanations supplied by a captcha,
// risk adapter, or internal backend. Known stable domain reasons and retry
// timings remain part of the backward-compatible public contract.
func TestPublicClaim5491ReasonIsContractNotBackendText(t *testing.T) {
	for _, tc := range []struct {
		name    string
		err     error
		status  int
		code    string
		include string
	}{
		{"risk-freeform", &faucet.ClaimError{Kind: faucet.ErrClaimRejected, Reason: "risk adapter failed: sqlite /private/auth.db"}, http.StatusForbidden, "claim_rejected", ""},
		{"captcha-freeform", &faucet.ClaimError{Kind: faucet.ErrCaptchaFailed, Reason: "captcha provider secret: /private/key"}, http.StatusUnprocessableEntity, "captcha_failed", ""},
		{"unavailable-freeform", &faucet.ClaimError{Kind: faucet.ErrFaucetUnavailable, Reason: "db connection failed: /private/key"}, http.StatusServiceUnavailable, "faucet_unavailable", ""},
		{"known-identity", &faucet.ClaimError{Kind: faucet.ErrClaimRejected, Reason: "invalid_wallet_challenge"}, http.StatusForbidden, "claim_rejected", "invalid_wallet_challenge"},
		{"known-rate", &faucet.ClaimError{Kind: faucet.ErrRateLimited, Reason: "IP rate limit exceeded", RetryAfterSeconds: 37}, http.StatusTooManyRequests, "rate_limited", "retry_after_seconds"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/v1/claim", nil)
			rec := httptest.NewRecorder()
			handleCreateClaimError(rec, req, tc.err)
			got := rec.Body.String()
			if rec.Code != tc.status || !strings.Contains(got, tc.code) {
				t.Fatalf("status=%d body=%s", rec.Code, got)
			}
			if strings.Contains(got, "/private") || strings.Contains(got, "sqlite") || strings.Contains(got, "risk adapter") || strings.Contains(got, "captcha provider") || strings.Contains(got, "db connection") {
				t.Fatalf("private adapter explanation escaped into HTTP: %s", got)
			}
			if tc.include != "" && !strings.Contains(got, tc.include) {
				t.Fatalf("public reason or retry value missing: %s", got)
			}
		})
	}
}
