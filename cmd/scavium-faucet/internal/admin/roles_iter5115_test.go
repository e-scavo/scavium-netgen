package admin

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// Iter5115: repeated and coalesced Authorization headers must fail closed
// for every administrative role, regardless of which credential appears first.
func TestRoleAuth5115RejectsAmbiguousAuthorization(t *testing.T) {
	for _, role := range []Role{RoleAdmin, RoleOperator, RoleViewer} {
		t.Run(string(role), func(t *testing.T) {
			called := 0
			h := RoleAuthMiddleware(map[Role]string{RoleAdmin: "adm", RoleOperator: "ops", RoleViewer: "view"}, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { called++; w.WriteHeader(http.StatusNoContent) }))
			token := map[Role]string{RoleAdmin: "adm", RoleOperator: "ops", RoleViewer: "view"}[role]
			cases := []struct {
				name   string
				values []string
			}{
				{"duplicate-identical", []string{"Bearer " + token, "Bearer " + token}},
				{"duplicate-conflicting", []string{"Bearer " + token, "Bearer invalid"}},
				{"duplicate-reversed", []string{"Bearer invalid", "Bearer " + token}},
				{"coalesced", []string{"Bearer " + token + ", Bearer invalid"}},
				{"coalesced-reversed", []string{"Bearer invalid, Bearer " + token}},
				{"missing", nil},
			}
			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					r := httptest.NewRequest(http.MethodGet, "/api/v1/admin/tokens", nil)
					for _, v := range tc.values {
						r.Header.Add("Authorization", v)
					}
					w := httptest.NewRecorder()
					h.ServeHTTP(w, r)
					if w.Code != http.StatusUnauthorized {
						t.Fatalf("status=%d", w.Code)
					}
				})
			}
			r := httptest.NewRequest(http.MethodGet, "/api/v1/admin/tokens", nil)
			r.Header.Set("Authorization", "Bearer "+token)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != http.StatusNoContent || called != 1 {
				t.Fatalf("single credential: status=%d calls=%d", w.Code, called)
			}
		})
	}
}
