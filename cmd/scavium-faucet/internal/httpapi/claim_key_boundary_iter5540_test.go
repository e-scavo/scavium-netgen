package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// A public claim key is part of the durable payout identity. Reject ambiguous
// HTTP encodings before invoking even a permissive claim adapter.
func TestClaim5540IdempotencyHeaderBoundary(t *testing.T) {
	tests := []struct {
		name       string
		keys       []string
		want       int
		normalized string
	}{
		{"absent", nil, http.StatusAccepted, ""},
		{"valid", []string{"claim-key-5540"}, http.StatusAccepted, "claim-key-5540"},
		{"legacy-padding", []string{" claim-key-5540 "}, http.StatusAccepted, "claim-key-5540"},
		{"duplicate", []string{"claim-A", "claim-B"}, http.StatusBadRequest, ""},
		{"comma-list", []string{"claim-A, claim-B"}, http.StatusBadRequest, ""},
		{"nonascii", []string{"clé"}, http.StatusBadRequest, ""},
		{"control", []string{"claim\tkey"}, http.StatusBadRequest, ""},
		{"too-long", []string{strings.Repeat("a", 129)}, http.StatusBadRequest, ""},
		{"explicit-empty", []string{""}, http.StatusBadRequest, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := &recordingClaimService{}
			request := httptest.NewRequest(http.MethodPost, "/api/v1/claim", strings.NewReader(`{"address":"0x52908400098527886E0F7030069857D2E4169EE7"}`))
			request.Header.Set("Content-Type", "application/json")
			for _, key := range tt.keys {
				request.Header.Add(idempotencyKeyHeader, key)
			}
			recorder := httptest.NewRecorder()
			NewHandler(Dependencies{ReadService: service}).ServeHTTP(recorder, request)
			if recorder.Code != tt.want {
				t.Fatalf("got %d want %d body=%s", recorder.Code, tt.want, recorder.Body.String())
			}
			if tt.want != http.StatusAccepted {
				if service.request.Address != (common.Address{}) {
					t.Fatal("invalid header reached claim service")
				}
				if !strings.Contains(recorder.Body.String(), `"invalid_request_key"`) {
					t.Fatalf("unexpected reason: %s", recorder.Body.String())
				}
			} else if service.request.IdempotencyKey != tt.normalized {
				t.Fatalf("key=%q want %q", service.request.IdempotencyKey, tt.normalized)
			}
		})
	}
}
