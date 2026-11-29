package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// A keyed campaign mutation must never reach an unprotected fallback, even
// when the request body is malformed or the key is repeated in HTTP headers.
func TestAdmin4396CampaignMutationNoUnprotectedFallback(t *testing.T) {
	prefix := "/api/v1/admin/campaigns/"
	handler := handleAdminCampaignDispatch(nil, nil, "", prefix)
	for _, route := range []struct{ method, path, body string }{
		{http.MethodPut, prefix + "campaign1", `{"broken":`},
		{http.MethodPost, prefix + "campaign1/disable", ""},
	} {
		t.Run(route.method+route.path, func(t *testing.T) {
			req := httptest.NewRequest(route.method, route.path, strings.NewReader(route.body))
			req.Header.Set("Idempotency-Key", "safe-key")
			if route.method == http.MethodPut {
				req.Header.Set("Content-Type", "application/json")
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != http.StatusServiceUnavailable {
				t.Fatalf("keyed mutation must fail closed: %d %s", rec.Code, rec.Body.String())
			}
			req2 := httptest.NewRequest(route.method, route.path, strings.NewReader(route.body))
			req2.Header.Add("Idempotency-Key", "safe-key")
			req2.Header.Add("Idempotency-Key", "another-key")
			if route.method == http.MethodPut {
				req2.Header.Set("Content-Type", "application/json")
			}
			rec2 := httptest.NewRecorder()
			handler.ServeHTTP(rec2, req2)
			if rec2.Code != http.StatusBadRequest {
				t.Fatalf("duplicate keys must fail validation: %d %s", rec2.Code, rec2.Body.String())
			}
		})
	}
}
