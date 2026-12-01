package admin

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRole5300AdminMethodAllowlist(t *testing.T) {
	const path = "/api/v1/admin/tokens"
	for _, method := range []string{http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
		if !RoleAllowsRequest(RoleAdmin, method, path) {
			t.Errorf("admin rejected supported method %s", method)
		}
	}
	for _, method := range []string{http.MethodConnect, http.MethodTrace, http.MethodOptions, "PROPFIND", "BREW", ""} {
		if RoleAllowsRequest(RoleAdmin, method, path) {
			t.Errorf("admin allowed unsupported method %q", method)
		}
	}
	count := 0
	h := RoleAuthMiddleware(map[Role]string{RoleAdmin: "admin-5300"}, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { count++; w.WriteHeader(http.StatusNoContent) }))
	for _, method := range []string{http.MethodConnect, http.MethodTrace, http.MethodOptions, "PROPFIND"} {
		req := httptest.NewRequest(method, path, nil)
		req.Header.Set("Authorization", "Bearer admin-5300")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Errorf("%s status %d", method, rec.Code)
		}
	}
	if count != 0 {
		t.Fatalf("unsupported method reached handler %d times", count)
	}
}
