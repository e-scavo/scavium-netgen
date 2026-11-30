package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAdmin4692RoleTokensWiredToHTTP(t *testing.T) {
	cfg := testConfig(t)
	cfg.AdminToken = "admin-4692"
	cfg.AdminOperatorToken = "operator-4692"
	cfg.AdminViewerToken = "viewer-4692"
	application := newTestApp(t, cfg)
	defer application.Close(context.Background()) //nolint:errcheck
	for _, tc := range []struct {
		token, method, path string
		want                int
	}{
		{"viewer-4692", http.MethodGet, "/api/v1/admin/dashboard", http.StatusOK},
		{"viewer-4692", http.MethodPost, "/api/v1/admin/mode", http.StatusForbidden},
		{"operator-4692", http.MethodPost, "/api/v1/admin/mode", http.StatusForbidden},
		{"admin-4692", http.MethodGet, "/api/v1/admin/dashboard", http.StatusOK},
		{"wrong", http.MethodGet, "/api/v1/admin/dashboard", http.StatusUnauthorized},
	} {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		req.Header.Set("Authorization", "Bearer "+tc.token)
		rec := httptest.NewRecorder()
		application.Handler.ServeHTTP(rec, req)
		if rec.Code != tc.want {
			t.Errorf("%s %s token=%s: got %d want %d", tc.method, tc.path, tc.token, rec.Code, tc.want)
		}
	}
}

func TestAdmin4693DuplicateRoleTokenDenied(t *testing.T) {
	cfg := testConfig(t)
	cfg.AdminToken = "duplicate-4693"
	cfg.AdminViewerToken = "duplicate-4693"
	application := newTestApp(t, cfg)
	defer application.Close(context.Background()) //nolint:errcheck
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/dashboard", nil)
	req.Header.Set("Authorization", "Bearer duplicate-4693")
	rec := httptest.NewRecorder()
	application.Handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("duplicate token: got %d want 401", rec.Code)
	}
}
