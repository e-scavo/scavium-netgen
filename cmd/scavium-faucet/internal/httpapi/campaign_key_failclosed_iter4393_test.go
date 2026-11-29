package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// A supplied request key is a durability promise, not optional metadata.
func TestAdmin4393CampaignMutationKeysFailClosed(t *testing.T) {
	prefix := "/api/v1/admin/campaigns/"
	handler := handleAdminCampaignDispatch(nil, nil, "", prefix)
	for _, tc := range []struct {
		name, method, path, body, key string
		want                          int
	}{
		{"update_keyed", http.MethodPut, prefix + "campaign1", `{}`, "stable-key", http.StatusServiceUnavailable},
		{"disable_keyed", http.MethodPost, prefix + "campaign1/disable", "", "stable-key", http.StatusServiceUnavailable},
		{"update_malformed", http.MethodPut, prefix + "campaign1", `{}`, " bad-key", http.StatusBadRequest},
		{"disable_malformed", http.MethodPost, prefix + "campaign1/disable", "", " bad-key", http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			req.Header.Set("Idempotency-Key", tc.key)
			if tc.method == http.MethodPut {
				req.Header.Set("Content-Type", "application/json")
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("status=%d want=%d body=%s", rec.Code, tc.want, rec.Body.String())
			}
		})
	}
}
