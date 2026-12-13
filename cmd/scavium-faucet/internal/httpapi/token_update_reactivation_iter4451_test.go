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

// Both legacy (unkeyed) and keyed updates must reject resurrection of disabled tokens.
func TestToken4451UpdateRequiresVerifiedActivationBothPaths(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "token4451.db")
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
	_, err = raw.ExecContext(ctx, `INSERT INTO faucet_tokens(id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES('token4451','TOK','Disabled','native','',18,'1','0',0,'','admin','',?,?)`, now, now)
	if err != nil {
		t.Fatal(err)
	}
	h := handleAdminTokenDispatch(admin.NewSQLiteReadAdminService(store), nil, "", "/api/v1/admin/tokens/")
	body := `{"symbol":"TOK","name":"Attempt","type":"native","decimals":18,"amount_wei":"2","daily_budget_wei":"0","enabled":true}`
	for _, key := range []string{"", "key4451"} {
		req := httptest.NewRequest(http.MethodPut, "/api/v1/admin/tokens/token4451", strings.NewReader(body))
		req.RemoteAddr = "192.0.2.21:4321"
		req.Header.Set("Content-Type", "application/json")
		if key != "" {
			req.Header.Set("Idempotency-Key", key)
		}
		rec := httptest.NewRecorder()
		h(rec, req)
		if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "token_activation_verification_required") {
			t.Fatalf("key=%q: status=%d body=%s", key, rec.Code, rec.Body.String())
		}
	}
	var enabled, audits, receipts int
	if err := raw.QueryRowContext(ctx, `SELECT enabled FROM faucet_tokens WHERE id='token4451'`).Scan(&enabled); err != nil {
		t.Fatal(err)
	}
	if err := raw.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target='token4451' AND action='token_update'`).Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if err := raw.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_token_request_results WHERE request_key='key4451'`).Scan(&receipts); err != nil {
		t.Fatal(err)
	}
	if enabled != 0 || audits != 0 || receipts != 0 {
		t.Fatalf("enabled=%d audits=%d receipts=%d", enabled, audits, receipts)
	}
}
