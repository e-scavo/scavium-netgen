package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestAdminTokenMethods1617 protects HTTP semantics independently of optional
// admin capabilities. An absent service must not mask a known resource/method.
func TestAdminTokenMethods1617(t *testing.T) {
	cases := []struct {
		name         string
		handler      http.HandlerFunc
		method, path string
		status       int
		allow        string
	}{
		{"list-invalid", handleAdminTokens(nil, nil, ""), http.MethodDelete, "/api/v1/admin/tokens", 405, "GET, POST"},
		{"list-valid-unavailable", handleAdminTokens(nil, nil, ""), http.MethodGet, "/api/v1/admin/tokens", 503, ""},
		{"create-valid-unavailable", handleAdminTokens(nil, nil, ""), http.MethodPost, "/api/v1/admin/tokens", 503, ""},
		{"update-invalid", handleAdminTokenDispatch(nil, nil, "", "/api/v1/admin/tokens/"), http.MethodGet, "/api/v1/admin/tokens/abc", 405, "PUT"},
		{"disable-invalid", handleAdminTokenDispatch(nil, nil, "", "/api/v1/admin/tokens/"), http.MethodDelete, "/api/v1/admin/tokens/abc/disable", 405, "POST"},
		{"update-valid-unavailable", handleAdminTokenDispatch(nil, nil, "", "/api/v1/admin/tokens/"), http.MethodPut, "/api/v1/admin/tokens/abc", 503, ""},
		{"disable-valid-unavailable", handleAdminTokenDispatch(nil, nil, "", "/api/v1/admin/tokens/"), http.MethodPost, "/api/v1/admin/tokens/abc/disable", 503, ""},
		{"unknown-resource", handleAdminTokenDispatch(nil, nil, "", "/api/v1/admin/tokens/"), http.MethodPost, "/api/v1/admin/tokens/abc/other", 404, ""},
		{"empty-resource", handleAdminTokenDispatch(nil, nil, "", "/api/v1/admin/tokens/"), http.MethodPost, "/api/v1/admin/tokens//disable", 404, ""},
		{"unknown-nested-resource", handleAdminTokenDispatch(nil, nil, "", "/api/v1/admin/tokens/"), http.MethodGet, "/api/v1/admin/tokens/abc/disable/extra", 404, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			tc.handler.ServeHTTP(rec, httptest.NewRequest(tc.method, tc.path, nil))
			if rec.Code != tc.status {
				t.Fatalf("status=%d want=%d body=%s", rec.Code, tc.status, rec.Body.String())
			}
			if got := rec.Header().Get("Allow"); got != tc.allow {
				t.Fatalf("Allow=%q want=%q", got, tc.allow)
			}
		})
	}
}
