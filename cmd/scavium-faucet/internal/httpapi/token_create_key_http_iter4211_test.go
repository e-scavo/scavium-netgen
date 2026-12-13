package httpapi

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"strings"
	"testing"
)

func TestToken4211CreateHTTPDurableReplayAndConflict(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tokens.db")
	s, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	h := handleAdminTokens(admin.NewSQLiteReadAdminService(s), nil, "")
	call := func(name, key string) *httptest.ResponseRecorder {
		t.Helper()
		body := `{"id":"token4211","symbol":"TST","name":"` + name + `","type":"native","decimals":18,"amount_wei":"1","daily_budget_wei":"0","enabled":true}`
		req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/tokens", strings.NewReader(body))
		req.RemoteAddr = "192.0.2.21:4321"
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", key)
		rec := httptest.NewRecorder()
		h(rec, req)
		return rec
	}
	first := call("Created", "key4211")
	if first.Code != http.StatusCreated {
		t.Fatalf("first %d %s", first.Code, first.Body.String())
	}
	replay := call("Created", "key4211")
	if replay.Code != http.StatusCreated || replay.Body.String() != first.Body.String() {
		t.Fatalf("replay %d %s vs %s", replay.Code, replay.Body.String(), first.Body.String())
	}
	conflict := call("Different", "key4211")
	if conflict.Code != http.StatusConflict {
		t.Fatalf("conflict %d %s", conflict.Code, conflict.Body.String())
	}
	raw, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	for _, q := range []string{`SELECT COUNT(*) FROM faucet_tokens WHERE id='token4211'`, `SELECT COUNT(*) FROM admin_token_request_results WHERE request_key='key4211'`, `SELECT COUNT(*) FROM admin_audit_logs WHERE target='token4211' AND action='token_create'`} {
		var n int
		if err = raw.QueryRowContext(context.Background(), q).Scan(&n); err != nil || n != 1 {
			t.Fatalf("%s: %d %v", q, n, err)
		}
	}
	_, err = raw.ExecContext(context.Background(), `UPDATE faucet_tokens SET name='Externally changed' WHERE id='token4211'`)
	if err != nil {
		t.Fatal(err)
	}
	stale := call("Created", "key4211")
	if stale.Code != http.StatusConflict {
		t.Fatalf("stale %d %s", stale.Code, stale.Body.String())
	}
}
