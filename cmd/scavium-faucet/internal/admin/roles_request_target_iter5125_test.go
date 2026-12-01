package admin

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// Iter5125: test the wire-level target rather than only the decoded path.
// A proxy and the Go mux must not disagree about which admin resource a
// non-admin credential can access.
func TestRole5125CanonicalRequestTarget(t *testing.T) {
	for _, role := range []Role{RoleViewer, RoleOperator} {
		token := "role-token"
		calls := 0
		h := RoleAuthMiddleware(map[Role]string{role: token}, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls++; w.WriteHeader(http.StatusNoContent) }))
		cases := []struct {
			name, target string
			allowed      bool
		}{
			{"canonical", "/api/v1/admin/dashboard", true},
			{"query", "/api/v1/admin/dashboard?view=compact", true},
			{"encoded-letter", "/api/v1/admin/dash%62oard", false},
			{"encoded-slash", "/api/v1/admin%2fdashboard", false},
			{"encoded-dot", "/api/v1/admin/%2e/dashboard", false},
			{"encoded-percent", "/api/v1/admin/dash%25board", false},
		}
		for _, tc := range cases {
			t.Run(string(role)+"/"+tc.name, func(t *testing.T) {
				r := httptest.NewRequest(http.MethodGet, tc.target, nil)
				r.Header.Set("Authorization", "Bearer "+token)
				w := httptest.NewRecorder()
				h.ServeHTTP(w, r)
				want := http.StatusForbidden
				if tc.allowed {
					want = http.StatusNoContent
				}
				if w.Code != want {
					t.Fatalf("status=%d want=%d", w.Code, want)
				}
			})
		}
		if calls != 2 {
			t.Fatalf("role %s: downstream calls=%d want=2", role, calls)
		}
	}
}

// Iter5126: operational POST permissions are checked against the exact wire
// target; a harmless-looking decoded claim path is not sufficient when the
// proxy supplied a different raw spelling.
func TestRole5126OperatorRetryWireTarget(t *testing.T) {
	calls := 0
	h := RoleAuthMiddleware(map[Role]string{RoleOperator: "ops"}, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls++; w.WriteHeader(http.StatusNoContent) }))
	cases := []struct {
		name, target string
		allowed      bool
	}{
		{"retry", "/api/v1/admin/claim/id/retry", true},
		{"retry-query", "/api/v1/admin/claim/id/retry?trace=1", true},
		{"encoded-retry", "/api/v1/admin/claim/id/%72etry", false},
		{"encoded-claim", "/api/v1/admin/%63laim/id/retry", false},
		{"encoded-separator", "/api/v1/admin/claim/id%2fretry", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost, tc.target, nil)
			r.Header.Set("Authorization", "Bearer ops")
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			want := http.StatusForbidden
			if tc.allowed {
				want = http.StatusNoContent
			}
			if w.Code != want {
				t.Fatalf("status=%d want=%d", w.Code, want)
			}
		})
	}
	if calls != 2 {
		t.Fatalf("downstream calls=%d want=2", calls)
	}
}
