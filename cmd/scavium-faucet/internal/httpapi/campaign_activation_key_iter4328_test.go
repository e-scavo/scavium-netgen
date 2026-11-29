package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAdmin4328CampaignVerifiedActivationFailsClosedForKeys(t *testing.T) {
	path := "/api/v1/admin/campaigns/c1/enable-verified"
	for _, tc := range []struct {
		name, method string
		keys         []string
		status       int
		code         string
	}{
		{"key", http.MethodPost, []string{"stable-key"}, http.StatusServiceUnavailable, "admin_idempotency_unavailable"},
		{"invalid", http.MethodPost, []string{"bad,key"}, http.StatusBadRequest, "invalid_request_key"},
		{"duplicate", http.MethodPost, []string{"one", "two"}, http.StatusBadRequest, "invalid_request_key"},
		{"method", http.MethodGet, []string{"stable-key"}, http.StatusMethodNotAllowed, "method_not_allowed"},
		{"legacy", http.MethodPost, nil, http.StatusServiceUnavailable, "authority_activation_unavailable"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, path, strings.NewReader("{}"))
			for _, key := range tc.keys {
				req.Header.Add("Idempotency-Key", key)
			}
			w := httptest.NewRecorder()
			handleAdminCampaignDispatch(nil, nil, "", "/api/v1/admin/campaigns/")(w, req)
			if w.Code != tc.status || !strings.Contains(w.Body.String(), tc.code) {
				t.Fatalf("got %d %s, want %d %s", w.Code, w.Body.String(), tc.status, tc.code)
			}
		})
	}
}
