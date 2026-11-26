package httpapi

import (
	"context"
	"errors"
	"net/http/httptest"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
	"strings"
	"testing"
)

type alertReader2952 struct {
	items []sqlite.CanonicalAlert2940
	err   error
	after string
	limit int
}

func (a *alertReader2952) ListCanonicalAlerts2940(_ context.Context, after string, limit int) ([]sqlite.CanonicalAlert2940, error) {
	a.after = after
	a.limit = limit
	return a.items, a.err
}
func TestCanonicalAlerts2952ReadOnlyAndBounds(t *testing.T) {
	a := &alertReader2952{items: []sqlite.CanonicalAlert2940{{ClaimID: "claim-1", Status: "missing_receipt"}}}
	h := handleAdminCanonicalAlerts2952(a)
	cases := []struct {
		method, path string
		status       int
	}{
		{"GET", "/api/v1/admin/canonical-alerts?limit=1&after=abc", 200},
		{"POST", "/api/v1/admin/canonical-alerts", 405},
		{"GET", "/api/v1/admin/canonical-alerts?limit=0", 400},
		{"GET", "/api/v1/admin/canonical-alerts?limit=501", 400},
		{"GET", "/api/v1/admin/canonical-alerts?limit=abc", 400},
		{"GET", "/api/v1/admin/canonical-alerts?after=" + strings.Repeat("a", 257), 400},
	}
	for _, tc := range cases {
		w := httptest.NewRecorder()
		h(w, httptest.NewRequest(tc.method, tc.path, nil))
		if w.Code != tc.status {
			t.Fatalf("%s %s: %d want %d", tc.method, tc.path, w.Code, tc.status)
		}
	}
	if a.after != "abc" || a.limit != 1 {
		t.Fatalf("pagination not forwarded: %+v", a)
	}
	a.err = errors.New("private DB error")
	w := httptest.NewRecorder()
	h(w, httptest.NewRequest("GET", "/api/v1/admin/canonical-alerts", nil))
	if w.Code != 503 || strings.Contains(w.Body.String(), "private DB error") {
		t.Fatalf("error disclosure: %d %s", w.Code, w.Body.String())
	}
	w = httptest.NewRecorder()
	handleAdminCanonicalAlerts2952(nil)(w, httptest.NewRequest("GET", "/api/v1/admin/canonical-alerts", nil))
	if w.Code != 503 {
		t.Fatalf("missing capability: %d", w.Code)
	}
}
