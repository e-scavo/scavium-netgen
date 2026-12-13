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
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

// A durable update receipt must never resurrect a token after a subsequent disable.
func TestToken4447UpdateDisableReplayAcrossReopen(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "token-cycle.db")
	store, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if _, err = raw.ExecContext(ctx, `INSERT INTO faucet_tokens(id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES('token4447','TOK','Initial','native','',18,'1','0',1,'','admin','',?,?)`, now, now); err != nil {
		t.Fatal(err)
	}
	call := func(method, path, key, body string) *httptest.ResponseRecorder {
		t.Helper()
		h := handleAdminTokenDispatch(admin.NewSQLiteReadAdminService(store), nil, "", "/api/v1/admin/tokens/")
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.RemoteAddr = "192.0.2.21:4321"
		req.Header.Set("Idempotency-Key", key)
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		rec := httptest.NewRecorder()
		h(rec, req)
		return rec
	}
	updateBody := `{"symbol":"TOK","name":"Updated","type":"native","decimals":18,"amount_wei":"2","daily_budget_wei":"0","enabled":true}`
	updatePath := "/api/v1/admin/tokens/token4447"
	disablePath := updatePath + "/disable"
	if rec := call(http.MethodPut, updatePath, "update4447", updateBody); rec.Code != 200 {
		t.Fatalf("update %d %s", rec.Code, rec.Body.String())
	}
	if rec := call(http.MethodPost, disablePath, "disable4447", ""); rec.Code != 200 {
		t.Fatalf("disable %d %s", rec.Code, rec.Body.String())
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	store, err = sqlite.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if rec := call(http.MethodPost, disablePath, "disable4447", ""); rec.Code != 200 {
		t.Fatalf("disable replay %d %s", rec.Code, rec.Body.String())
	}
	if rec := call(http.MethodPut, updatePath, "update4447", updateBody); rec.Code != 409 {
		t.Fatalf("obsolete update replay %d %s", rec.Code, rec.Body.String())
	}
	var enabled, updates, disables int
	if err := raw.QueryRowContext(ctx, `SELECT enabled FROM faucet_tokens WHERE id='token4447'`).Scan(&enabled); err != nil {
		t.Fatal(err)
	}
	if err := raw.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target='token4447' AND action='token_update'`).Scan(&updates); err != nil {
		t.Fatal(err)
	}
	if err := raw.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target='token4447' AND action='token_disable'`).Scan(&disables); err != nil {
		t.Fatal(err)
	}
	if enabled != 0 || updates != 1 || disables != 1 {
		t.Fatalf("enabled=%d update audits=%d disable audits=%d", enabled, updates, disables)
	}
}

// A rejected stale update must not consume a new key or alter a newer disable receipt.
func TestToken4448RejectedUpdateDoesNotConsumeNewKey(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "token-rejected.db")
	store, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	raw, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if _, err := raw.ExecContext(ctx, `INSERT INTO faucet_tokens(id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES('token4448','TOK','Initial','native','',18,'1','0',1,'','admin','',?,?)`, now, now); err != nil {
		t.Fatal(err)
	}
	h := handleAdminTokenDispatch(admin.NewSQLiteReadAdminService(store), nil, "", "/api/v1/admin/tokens/")
	call := func(method, key, body string) *httptest.ResponseRecorder {
		t.Helper()
		p := "/api/v1/admin/tokens/token4448"
		if method == http.MethodPost {
			p += "/disable"
		}
		req := httptest.NewRequest(method, p, strings.NewReader(body))
		req.RemoteAddr = "192.0.2.21:4321"
		req.Header.Set("Idempotency-Key", key)
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		rec := httptest.NewRecorder()
		h(rec, req)
		return rec
	}
	if rec := call(http.MethodPost, "disable4448", ""); rec.Code != 200 {
		t.Fatalf("disable %d %s", rec.Code, rec.Body.String())
	}
	body := `{"symbol":"TOK","name":"Attempt","type":"native","decimals":18,"amount_wei":"2","daily_budget_wei":"0","enabled":true}`
	if rec := call(http.MethodPut, "update4448", body); rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "token_activation_verification_required") {
		t.Fatalf("disabled token update must require verified activation: %d %s", rec.Code, rec.Body.String())
	}
	var count int
	if err := raw.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_token_request_results WHERE request_key='update4448'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("failed update consumed key: %d", count)
	}
	if rec := call(http.MethodPost, "disable4448", ""); rec.Code != 200 {
		t.Fatalf("disable replay %d %s", rec.Code, rec.Body.String())
	}
}
