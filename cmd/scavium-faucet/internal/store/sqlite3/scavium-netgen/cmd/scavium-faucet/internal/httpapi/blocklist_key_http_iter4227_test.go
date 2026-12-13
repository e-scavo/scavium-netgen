package httpapi

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
)

func TestBlocklist4227HTTPDurableReplayConflictAndStale(t *testing.T) {
	path := filepath.Join(t.TempDir(), "blocklist.db")
	s, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	h := handleAdminBlocklist(admin.NewSQLiteReadAdminService(s), nil, "")
	call := func(method, reason, key string) *httptest.ResponseRecorder {
		t.Helper()
		uri := "/api/v1/admin/blocklist"
		body := `{"key_type":"ip","value":"203.0.113.47","reason":"` + reason + `"}`
		if method == http.MethodDelete {
			uri += "?key_type=ip&value=203.0.113.47"
		}
		req := httptest.NewRequest(method, uri, strings.NewReader(body))
		req.RemoteAddr = "192.0.2.21:4321"
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", key)
		rec := httptest.NewRecorder()
		h(rec, req)
		return rec
	}
	for _, tc := range []struct {
		method, reason, key string
		want                int
	}{
		{http.MethodPost, "first", "key4227", 201},
		{http.MethodPost, "first", "key4227", 201},
		{http.MethodPost, "other", "key4227", 409},
		{http.MethodDelete, "", "remove4227", 200},
		{http.MethodDelete, "", "remove4227", 200},
		{http.MethodPost, "first", "key4227", 409},
	} {
		rec := call(tc.method, tc.reason, tc.key)
		if rec.Code != tc.want {
			t.Fatalf("%s %s: %d %s", tc.method, tc.key, rec.Code, rec.Body.String())
		}
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, q := range []string{`SELECT COUNT(*) FROM admin_blocklist_request_results WHERE request_key IN ('key4227','remove4227')`, `SELECT COUNT(*) FROM admin_audit_logs WHERE action IN ('blocklist_add','blocklist_remove')`} {
		var n int
		if err := db.QueryRowContext(context.Background(), q).Scan(&n); err != nil || n != 2 {
			t.Fatalf("%s: %d %v", q, n, err)
		}
	}
}
