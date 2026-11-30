package admin

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAdmin4687RoleMatrix(t *testing.T) {
	cases := []struct {
		role         Role
		method, path string
		allowed      bool
	}{
		{RoleViewer, "GET", "/api/v1/admin/tokens", true},
		{RoleViewer, "POST", "/api/v1/admin/claim/one/retry", false},
		{RoleOperator, "GET", "/api/v1/admin/tokens", true},
		{RoleOperator, "POST", "/api/v1/admin/claim/one/retry", true},
		{RoleOperator, "POST", "/api/v1/admin/claim/one/cancel", true},
		{RoleOperator, "POST", "/api/v1/admin/tokens/one/disable", false},
		{RoleOperator, "POST", "/api/v1/admin/claim/one/enable", false},
		{RoleOperator, "PUT", "/api/v1/admin/campaigns/one", false},
		{RoleAdmin, "PUT", "/api/v1/admin/campaigns/one", true},
		{Role("unknown"), "GET", "/api/v1/admin/tokens", false},
	}
	for _, c := range cases {
		if got := RoleAllowsRequest(c.role, c.method, c.path); got != c.allowed {
			t.Errorf("%s %s %s: got %v want %v", c.role, c.method, c.path, got, c.allowed)
		}
	}
}

func TestAdmin4688RoleMiddleware(t *testing.T) {
	calls := 0
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		role, ok := RoleFromContext(r.Context())
		if !ok || role == "" {
			t.Error("missing role")
		}
		w.WriteHeader(204)
	})
	h := RoleAuthMiddleware(map[Role]string{RoleAdmin: "adm", RoleOperator: "ops", RoleViewer: "view"}, inner)
	cases := []struct {
		token, method, path string
		status              int
	}{
		{"view", "GET", "/api/v1/admin/tokens", 204},
		{"view", "POST", "/api/v1/admin/claim/a/retry", 403},
		{"ops", "POST", "/api/v1/admin/claim/a/retry", 204},
		{"ops", "POST", "/api/v1/admin/tokens/a/disable", 403},
		{"adm", "POST", "/api/v1/admin/tokens/a/disable", 204},
		{"bad", "GET", "/api/v1/admin/tokens", 401},
	}
	for _, c := range cases {
		r := httptest.NewRequest(c.method, c.path, nil)
		r.Header.Set("Authorization", "Bearer "+c.token)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != c.status {
			t.Errorf("%s %s: %d != %d", c.method, c.path, w.Code, c.status)
		}
	}
	if calls != 3 {
		t.Fatalf("called %d times", calls)
	}
	// Ambiguous role tokens must fail closed.
	dup := RoleAuthMiddleware(map[Role]string{RoleAdmin: "same", RoleViewer: "same"}, inner)
	r := httptest.NewRequest("GET", "/api/v1/admin/tokens", nil)
	r.Header.Set("Authorization", "Bearer same")
	w := httptest.NewRecorder()
	dup.ServeHTTP(w, r)
	if w.Code != 401 {
		t.Fatalf("duplicate credentials: %d", w.Code)
	}
}
