package httpapi

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	storesqlite "scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

func TestAdmin4273ModeHTTPDurableReplay(t *testing.T) {
	db, err := storesqlite.Open(filepath.Join(t.TempDir(), "mode.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	svc := admin.NewSQLiteReadAdminService(db)
	run := func(key, mode string, want int) {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/faucet/mode", strings.NewReader(`{"mode":"`+mode+`"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", key)
		rec := httptest.NewRecorder()
		handleAdminSetMode(svc, nil, "")(rec, req)
		if rec.Code != want {
			t.Fatalf("mode %s key %s: %d want %d: %s", mode, key, rec.Code, want, rec.Body.String())
		}
	}
	run("key-1", "paused", 200)
	run("key-1", "paused", 200)
	run("key-1", "active", 409)
	run("key-2", "active", 200)
	run("key-1", "paused", 409)
	audits, err := db.ListAdminAudit(httptest.NewRequest(http.MethodGet, "/", nil).Context(), 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(audits) != 2 {
		t.Fatalf("audits %d want 2", len(audits))
	}
}

func TestAdmin4275ModeKeyFailsClosedWithoutDurableAdapter(t *testing.T) {
	svc := admin.NewInMemoryAdminService()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/faucet/mode", strings.NewReader(`{"mode":"paused"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", "requires-durable-ledger")
	rec := httptest.NewRecorder()
	handleAdminSetMode(svc, nil, "")(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "admin_idempotency_unavailable") {
		t.Fatalf("unexpected response %s", rec.Body.String())
	}
}
