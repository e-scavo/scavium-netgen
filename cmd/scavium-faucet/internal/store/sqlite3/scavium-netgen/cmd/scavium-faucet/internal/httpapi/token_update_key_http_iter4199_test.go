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

func TestTokenUpdate4199HTTPReplayAndConflict(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "token-update.db")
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
	_, err = raw.ExecContext(ctx, `INSERT INTO faucet_tokens(id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES('update4199','TOK','Token','native','',18,'1','0',1,'','admin','',?,?)`, now, now)
	if err != nil {
		t.Fatal(err)
	}
	h := handleAdminTokenDispatch(admin.NewSQLiteReadAdminService(store), nil, "", "/api/v1/admin/tokens/")
	call := func(name, key string) *httptest.ResponseRecorder {
		t.Helper()
		body := `{"symbol":"TOK","name":"` + name + `","type":"native","decimals":18,"amount_wei":"2","daily_budget_wei":"0","enabled":true}`
		req := httptest.NewRequest(http.MethodPut, "/api/v1/admin/tokens/update4199", strings.NewReader(body))
		req.RemoteAddr = "192.0.2.21:4321"
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", key)
		rec := httptest.NewRecorder()
		h(rec, req)
		return rec
	}
	first := call("Changed", "key4199")
	if first.Code != 200 {
		t.Fatalf("initial %d %s", first.Code, first.Body.String())
	}
	replay := call("Changed", "key4199")
	if replay.Code != 200 || replay.Body.String() != first.Body.String() {
		t.Fatalf("replay %d %s vs %s", replay.Code, replay.Body.String(), first.Body.String())
	}
	collision := call("Different", "key4199")
	if collision.Code != 409 {
		t.Fatalf("collision %d %s", collision.Code, collision.Body.String())
	}
	var count int
	if err := raw.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target='update4199' AND action='token_update'`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("audit %d %v", count, err)
	}
	_, err = raw.ExecContext(ctx, `UPDATE faucet_tokens SET name='Externally changed' WHERE id='update4199'`)
	if err != nil {
		t.Fatal(err)
	}
	stale := call("Changed", "key4199")
	if stale.Code != 409 {
		t.Fatalf("stale %d %s", stale.Code, stale.Body.String())
	}
}
