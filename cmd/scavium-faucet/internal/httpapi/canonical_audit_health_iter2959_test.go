package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
	"strings"
	"testing"
)

type auditHealthReader2959 struct {
	alertReader2952
	calls int
}

func (r *auditHealthReader2959) CanonicalAuditHealth2958(context.Context) (sqlite.CanonicalAuditHealth2958, error) {
	r.calls++
	return sqlite.CanonicalAuditHealth2958{Successes: 4, Failures: 2, LastCount: 10}, nil
}
func TestCanonicalAuditHealth2959AdminRouterAndMethods(t *testing.T) {
	r := &auditHealthReader2959{}
	h := NewHandler(Dependencies{AdminToken: testAdminToken, CanonicalAlertReader: r})
	for _, tc := range []struct {
		method, token string
		want          int
	}{
		{http.MethodGet, "", 401}, {http.MethodGet, "invalid", 401},
		{http.MethodPost, "", 401}, {http.MethodPost, testAdminToken, 405},
		{http.MethodGet, testAdminToken, 200},
	} {
		req := httptest.NewRequest(tc.method, "/api/v1/admin/canonical-audit/health", nil)
		if tc.token != "" {
			req.Header.Set("Authorization", "Bearer "+tc.token)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != tc.want {
			t.Fatalf("%s %s: %d want %d %s", tc.method, tc.token, rec.Code, tc.want, rec.Body.String())
		}
		if tc.want == 200 && !strings.Contains(rec.Body.String(), `"successes":4`) {
			t.Fatalf("unexpected body: %s", rec.Body.String())
		}
	}
	if r.calls != 1 {
		t.Fatalf("unauthorized request reached health store: %d", r.calls)
	}
}
