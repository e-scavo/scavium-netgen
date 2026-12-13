package httpapi

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
)

func TestAdminTokenDisable4190HTTPDurableReplayAndConflict(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "token-http.db")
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
	for _, id := range []string{"token4190a", "token4190b"} {
		_, err = raw.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES (?,?,?,'native','',18,'1','0',1,'','admin','',?,?)`, id, "TOK", "Token", now, now)
		if err != nil {
			t.Fatal(err)
		}
		_, err = raw.ExecContext(ctx, `INSERT INTO campaigns (id,name,token_id,scope,enabled,created_at,updated_at) VALUES (?,?,?,'public',1,?,?)`, "campaign_"+id, "Test", id, now, now)
		if err != nil {
			t.Fatal(err)
		}
	}
	h := handleAdminTokenDispatch(admin.NewSQLiteReadAdminService(store), nil, "", "/api/v1/admin/tokens/")
	call := func(id, key string) int {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/tokens/"+id+"/disable", nil)
		req.RemoteAddr = "192.0.2.21:4321"
		if key != "" {
			req.Header.Set("Idempotency-Key", key)
		}
		rec := httptest.NewRecorder()
		h(rec, req)
		if rec.Code != 200 && rec.Code != 409 {
			t.Logf("response: %s", rec.Body.String())
		}
		return rec.Code
	}
	if code := call("token4190a", "http4190"); code != 200 {
		t.Fatalf("initial: %d", code)
	}
	if code := call("token4190a", "http4190"); code != 200 {
		t.Fatalf("replay: %d", code)
	}
	if code := call("token4190b", "http4190"); code != 409 {
		t.Fatalf("conflict: %d", code)
	}
	var count int
	if err := raw.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target='token4190a' AND action='token_disable'`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("audit: %d %v", count, err)
	}
	if err := raw.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_token_request_results WHERE request_key='http4190'`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("ledger: %d %v", count, err)
	}
	for _, id := range []string{"token4190a", "campaign_token4190a"} {
		table := "faucet_tokens"
		if id == "campaign_token4190a" {
			table = "campaigns"
		}
		var enabled int
		if err := raw.QueryRowContext(ctx, "SELECT enabled FROM "+table+" WHERE id=?", id).Scan(&enabled); err != nil || enabled != 0 {
			t.Fatalf("%s enabled=%d %v", id, enabled, err)
		}
	}
	if code := call("token4190b", "  "); code != 400 {
		t.Fatalf("blank key: %d", code)
	}
}

func TestAdminTokenDisable4191HTTPReplayStateConflict(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "replay-state.db")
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
	_, err = raw.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES ('token4191','TOK','Token','native','',18,'1','0',1,'','admin','',?,?)`, now, now)
	if err != nil {
		t.Fatal(err)
	}
	h := handleAdminTokenDispatch(admin.NewSQLiteReadAdminService(store), nil, "", "/api/v1/admin/tokens/")
	call := func() *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/tokens/token4191/disable", nil)
		req.RemoteAddr = "192.0.2.21:4321"
		req.Header.Set("Idempotency-Key", "key4191")
		rec := httptest.NewRecorder()
		h(rec, req)
		return rec
	}
	if rec := call(); rec.Code != 200 {
		t.Fatalf("initial: %d %s", rec.Code, rec.Body.String())
	}
	if _, err := raw.ExecContext(ctx, `UPDATE faucet_tokens SET enabled=1 WHERE id='token4191'`); err != nil {
		t.Fatal(err)
	}
	if rec := call(); rec.Code != 409 {
		t.Fatalf("stale token: %d %s", rec.Code, rec.Body.String())
	}
	if _, err := raw.ExecContext(ctx, `UPDATE faucet_tokens SET enabled=0 WHERE id='token4191'`); err != nil {
		t.Fatal(err)
	}
	if _, err := raw.ExecContext(ctx, `INSERT INTO campaigns (id,name,token_id,scope,enabled,created_at,updated_at) VALUES ('campaign4191','Test','token4191','public',1,?,?)`, now, now); err != nil {
		t.Fatal(err)
	}
	if rec := call(); rec.Code != 409 {
		t.Fatalf("stale campaign: %d %s", rec.Code, rec.Body.String())
	}
}
