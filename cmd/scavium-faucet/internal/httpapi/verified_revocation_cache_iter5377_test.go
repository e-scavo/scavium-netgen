package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestVerifiedRevocation5377NoStoreForSensitiveResponses(t *testing.T) {
	handler := handleVerifiedRevocation5352(Dependencies{})
	for _, method := range []string{http.MethodPost, http.MethodGet} {
		req := httptest.NewRequest(method, "/api/v1/admin/verified-revocation", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if got := rec.Header().Get("Cache-Control"); got != "no-store" {
			t.Fatalf("method=%s cache-control=%q", method, got)
		}
		if rec.Code != http.StatusServiceUnavailable && rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("method=%s status=%d", method, rec.Code)
		}
	}
}
