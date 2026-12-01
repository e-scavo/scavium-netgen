package admin

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRoleAuth5431RejectsCaseVariantAuthorization(t *testing.T) {
	hits := 0
	h := RoleAuthMiddleware(map[Role]string{RoleAdmin: "adm5431"}, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { hits++; w.WriteHeader(http.StatusNoContent) }))
	for _, tc := range []struct {
		name    string
		headers http.Header
		want    int
	}{
		{"canonical", http.Header{"Authorization": {"Bearer adm5431"}}, http.StatusNoContent},
		{"lowercase", http.Header{"authorization": {"Bearer adm5431"}}, http.StatusNoContent},
		{"duplicated-same", http.Header{"Authorization": {"Bearer adm5431"}, "authorization": {"Bearer adm5431"}}, http.StatusUnauthorized},
		{"duplicated-conflict", http.Header{"Authorization": {"Bearer adm5431"}, "AUTHORIZATION": {"Bearer attacker"}}, http.StatusUnauthorized},
		{"multiple-values", http.Header{"authorization": {"Bearer adm5431", "Bearer adm5431"}}, http.StatusUnauthorized},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/api/v1/admin/tokens", nil)
			r.Header = tc.headers
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != tc.want {
				t.Fatalf("status %d want %d", w.Code, tc.want)
			}
		})
	}
	if hits != 2 {
		t.Fatalf("successful requests %d want 2", hits)
	}
}
