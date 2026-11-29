package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestQueue4243KeyedMutationsFailClosed(t *testing.T) {
	h := NewHandler(testAdminDeps())
	for _, route := range []string{
		"/api/v1/admin/queue/retry", "/api/v1/admin/queue/cancel",
		"/api/v1/admin/claim/claim4243/retry", "/api/v1/admin/claim/claim4243/cancel",
	} {
		for _, tc := range []struct {
			name string
			keys []string
			want int
		}{
			{"valid", []string{"queue-4243"}, http.StatusServiceUnavailable},
			{"empty", []string{""}, http.StatusBadRequest},
			{"spaces", []string{"   "}, http.StatusBadRequest},
			{"too-long", []string{strings.Repeat("a", 129)}, http.StatusBadRequest},
			{"duplicate", []string{"one", "two"}, http.StatusBadRequest},
		} {
			t.Run(route+"/"+tc.name, func(t *testing.T) {
				req := httptest.NewRequest(http.MethodPost, route, strings.NewReader(`{"id":"claim4243"}`))
				req.Header.Set("Authorization", "Bearer "+testAdminToken)
				req.Header.Set("Content-Type", "application/json")
				for _, key := range tc.keys {
					req.Header.Add(idempotencyKeyHeader, key)
				}
				rec := httptest.NewRecorder()
				if strings.Contains(route, "/admin/claim/") {
					handleAdminClaimDispatch(testAdminDeps().AdminService, nil, "", "/api/v1/admin/claim/").ServeHTTP(rec, req)
				} else {
					h.ServeHTTP(rec, req)
				}
				if rec.Code != tc.want {
					t.Fatalf("status=%d want=%d body=%s", rec.Code, tc.want, rec.Body.String())
				}
			})
		}
	}
}
