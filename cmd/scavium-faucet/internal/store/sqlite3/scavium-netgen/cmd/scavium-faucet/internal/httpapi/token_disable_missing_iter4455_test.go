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
)

func TestToken4455DisableMissingOrAlreadyDisabledDoesNotConsumeKey(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "token4455.db")
	s, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	raw, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	h := handleAdminTokenDispatch(admin.NewSQLiteReadAdminService(s), nil, "", "/api/v1/admin/tokens/")
	call := func(id, key string) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(http.MethodPost, "/api/v1/admin/tokens/"+id+"/disable", nil)
		r.RemoteAddr = "192.0.2.21:4321"
		if key != "" {
			r.Header.Set("Idempotency-Key", key)
		}
		w := httptest.NewRecorder()
		h(w, r)
		return w
	}
	for _, key := range []string{"", "missing4455"} {
		w := call("missing4455", key)
		if w.Code != 404 || !strings.Contains(w.Body.String(), "token_not_found_or_disabled") {
			t.Fatalf("missing key=%q: %d %s", key, w.Code, w.Body.String())
		}
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	_, err = raw.ExecContext(ctx, `INSERT INTO faucet_tokens(id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES('missing4455','TOK','Token','native','',18,'1','0',1,'','admin','',?,?)`, now, now)
	if err != nil {
		t.Fatal(err)
	}
	w := call("missing4455", "missing4455")
	if w.Code != 200 {
		t.Fatalf("retry after create: %d %s", w.Code, w.Body.String())
	}
	if w = call("missing4455", "missing4455"); w.Code != 200 {
		t.Fatalf("replay: %d %s", w.Code, w.Body.String())
	}
	for _, key := range []string{"", "different4455"} {
		w = call("missing4455", key)
		if w.Code != 404 {
			t.Fatalf("disabled key=%q: %d %s", key, w.Code, w.Body.String())
		}
	}
	var enabled, audits, receipts int
	if err = raw.QueryRowContext(ctx, `SELECT enabled FROM faucet_tokens WHERE id='missing4455'`).Scan(&enabled); err != nil {
		t.Fatal(err)
	}
	if err = raw.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target='missing4455' AND action='token_disable'`).Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if err = raw.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_token_request_results WHERE request_key IN ('missing4455','different4455')`).Scan(&receipts); err != nil {
		t.Fatal(err)
	}
	if enabled != 0 || audits != 1 || receipts != 1 {
		t.Fatalf("enabled=%d audits=%d receipts=%d", enabled, audits, receipts)
	}
}

// A durable receipt belongs to the original target and actor; it must not
// silently disable another token with the same request key.
func TestToken4457DisableKeyCannotMoveToAnotherToken(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "token4457.db")
	s, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	raw, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	now := time.Now().UTC().Format(time.RFC3339Nano)
	for _, id := range []string{"token4457a", "token4457b"} {
		_, err = raw.ExecContext(ctx, `INSERT INTO faucet_tokens(id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES(?,'TOK','Token','native','',18,'1','0',1,'','admin','',?,?)`, id, now, now)
		if err != nil {
			t.Fatal(err)
		}
	}
	h := handleAdminTokenDispatch(admin.NewSQLiteReadAdminService(s), nil, "", "/api/v1/admin/tokens/")
	call := func(id string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, "/api/v1/admin/tokens/"+id+"/disable", nil)
		r.RemoteAddr = "192.0.2.21:4321"
		r.Header.Set("Idempotency-Key", "same4457")
		w := httptest.NewRecorder()
		h(w, r)
		return w
	}
	if w := call("token4457a"); w.Code != 200 {
		t.Fatalf("first %d %s", w.Code, w.Body.String())
	}
	if w := call("token4457b"); w.Code != 409 || !strings.Contains(w.Body.String(), "token_request_key_conflict") {
		t.Fatalf("collision %d %s", w.Code, w.Body.String())
	}
	if w := call("token4457a"); w.Code != 200 {
		t.Fatalf("replay %d %s", w.Code, w.Body.String())
	}
	var enabled, audits, receipts int
	if err = raw.QueryRowContext(ctx, `SELECT enabled FROM faucet_tokens WHERE id='token4457b'`).Scan(&enabled); err != nil {
		t.Fatal(err)
	}
	if err = raw.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='token_disable' AND target IN ('token4457a','token4457b')`).Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if err = raw.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_token_request_results WHERE request_key='same4457'`).Scan(&receipts); err != nil {
		t.Fatal(err)
	}
	if enabled != 1 || audits != 1 || receipts != 1 {
		t.Fatalf("second enabled=%d audits=%d receipts=%d", enabled, audits, receipts)
	}
}
