package httpapi

import (
	"net/http"
	"net/http/httptest"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
	"strings"
	"testing"
)

// Verify authorization on the fully assembled router, not merely the isolated handler.
func TestCanonicalAlerts2953RouterAuthorization(t *testing.T) {
	reader := &alertReader2952{items: []sqlite.CanonicalAlert2940{{ClaimID: "secret-claim", Status: "missing_receipt"}}}
	for _, tc := range []struct {
		name, token string
		enabled     bool
		want        int
		calls       bool
	}{
		{"anonymous", "", true, http.StatusUnauthorized, false},
		{"wrong-token", "wrong", true, http.StatusUnauthorized, false},
		{"valid-token", testAdminToken, true, http.StatusOK, true},
		{"disabled-admin", testAdminToken, false, http.StatusServiceUnavailable, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reader.after = ""
			reader.limit = 0
			deps := Dependencies{CanonicalAlertReader: reader}
			if tc.enabled {
				deps.AdminToken = testAdminToken
			}
			req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/canonical-alerts?limit=1&after=cursor", nil)
			if tc.token != "" {
				req.Header.Set("Authorization", "Bearer "+tc.token)
			}
			rec := httptest.NewRecorder()
			NewHandler(deps).ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("status %d, want %d: %s", rec.Code, tc.want, rec.Body.String())
			}
			if strings.Contains(rec.Body.String(), "secret-claim") != tc.calls {
				t.Fatalf("unexpected alert disclosure: %s", rec.Body.String())
			}
			if tc.calls && (reader.after != "cursor" || reader.limit != 1) {
				t.Fatalf("pagination not forwarded: %+v", reader)
			}
			if !tc.calls && reader.limit != 0 {
				t.Fatal("unauthorized request invoked reader")
			}
		})
	}
}

// Method validation must remain behind the admin authentication boundary.
func TestCanonicalAlerts2954MethodsBehindAuthorization(t *testing.T) {
	reader := &alertReader2952{}
	handler := NewHandler(Dependencies{AdminToken: testAdminToken, CanonicalAlertReader: reader})
	for _, tc := range []struct {
		name, method, token string
		want                int
	}{
		{"anonymous-post", http.MethodPost, "", http.StatusUnauthorized},
		{"wrong-post", http.MethodPost, "invalid", http.StatusUnauthorized},
		{"authorized-post", http.MethodPost, testAdminToken, http.StatusMethodNotAllowed},
		{"authorized-get", http.MethodGet, testAdminToken, http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, "/api/v1/admin/canonical-alerts", nil)
			if tc.token != "" {
				req.Header.Set("Authorization", "Bearer "+tc.token)
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("status %d want %d: %s", rec.Code, tc.want, rec.Body.String())
			}
		})
	}
}
