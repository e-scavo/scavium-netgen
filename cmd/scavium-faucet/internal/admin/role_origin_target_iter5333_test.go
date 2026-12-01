package admin

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestAdmin5333PrivilegedRequestTargetOriginForm(t *testing.T) {
	called := 0
	h := RoleAuthMiddleware(map[Role]string{RoleAdmin: "adm5333", RoleViewer: "view5333"}, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { called++; w.WriteHeader(http.StatusNoContent) }))
	for _, role := range []struct{ name, token string }{{"admin", "adm5333"}, {"viewer", "view5333"}} {
		for _, tc := range []struct {
			name   string
			mutate func(*http.Request)
		}{
			{"absolute-scheme", func(r *http.Request) { r.URL.Scheme = "https"; r.URL.Host = "api.example" }},
			{"authority-only", func(r *http.Request) { r.URL.Host = "api.example" }},
			{"user-info", func(r *http.Request) { r.URL.User = url.User("unexpected") }},
			{"fragment", func(r *http.Request) { r.URL.Fragment = "hidden" }},
			{"raw-fragment", func(r *http.Request) { r.URL.RawFragment = "hidden" }},
		} {
			t.Run(role.name+"/"+tc.name, func(t *testing.T) {
				r := httptest.NewRequest(http.MethodGet, "/api/v1/admin/dashboard", nil)
				r.Header.Set("Authorization", "Bearer "+role.token)
				tc.mutate(r)
				w := httptest.NewRecorder()
				h.ServeHTTP(w, r)
				if w.Code != http.StatusForbidden {
					t.Fatalf("status=%d", w.Code)
				}
			})
		}
		t.Run(role.name+"/origin-form-query", func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/api/v1/admin/dashboard?limit=1", nil)
			r.Header.Set("Authorization", "Bearer "+role.token)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != http.StatusNoContent {
				t.Fatalf("status=%d", w.Code)
			}
		})
	}
	if called != 2 {
		t.Fatalf("authorized calls=%d, want 2", called)
	}
}
