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
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

// Iter4905: force the audit insertion to fail *inside* the campaign mutation
// transaction. Neither the state change nor the idempotency receipt may escape
// the rollback. Once the fault is removed, the same request key must succeed
// exactly once, including after reopening the database.
func TestCampaign4905AuditFailureRollsBackKeyedMutationAndReceipt(t *testing.T) {
	for _, mode := range []string{"update", "disable"} {
		for _, fault := range []string{"audit", "receipt"} {
			t.Run(mode+"/"+fault, func(t *testing.T) {
				ctx := context.Background()
				path := filepath.Join(t.TempDir(), "audit-failure.db")
				db, err := testfixture.Open(t, path)
				if err != nil {
					t.Fatal(err)
				}
				defer db.Close()
				raw, err := sql.Open("sqlite", path)
				if err != nil {
					t.Fatal(err)
				}
				defer raw.Close()
				collection := handleAdminCampaigns(admin.NewSQLiteReadAdminService(db), nil, "")
				item := handleAdminCampaignDispatch(admin.NewSQLiteReadAdminService(db), nil, "", "/api/v1/admin/campaigns/")
				send := func(h http.HandlerFunc, method, endpoint, body, key string) *httptest.ResponseRecorder {
					t.Helper()
					r := httptest.NewRequest(method, endpoint, strings.NewReader(body))
					if body != "" {
						r.Header.Set("Content-Type", "application/json")
					}
					if key != "" {
						r.Header.Set(idempotencyKeyHeader, key)
					}
					w := httptest.NewRecorder()
					h.ServeHTTP(w, r)
					return w
				}
				created := send(collection, http.MethodPost, "/api/v1/admin/campaigns", `{"id":"fault4905","name":"Original","scope":"public","enabled":true}`, "")
				if created.Code != http.StatusCreated {
					t.Fatalf("create: %d %s", created.Code, created.Body.String())
				}
				action, method, endpoint, body := "campaign_update", http.MethodPut, "/api/v1/admin/campaigns/fault4905", `{"id":"fault4905","name":"Changed","scope":"public","enabled":true}`
				if mode == "disable" {
					action, method, endpoint, body = "campaign_disable", http.MethodPost, endpoint+"/disable", ""
				}
				key := "fault4905-" + mode
				trigger := "CREATE TRIGGER reject4905 BEFORE INSERT ON admin_audit_logs WHEN NEW.action='" + action + "' BEGIN SELECT RAISE(ABORT, 'audit unavailable'); END"
				if fault == "receipt" {
					trigger = "CREATE TRIGGER reject4905 BEFORE INSERT ON admin_campaign_mutation_results WHEN NEW.operation='" + mode + "' BEGIN SELECT RAISE(ABORT, 'receipt unavailable'); END"
				}
				if _, err := raw.ExecContext(ctx, trigger); err != nil {
					t.Fatal(err)
				}
				failed := send(item, method, endpoint, body, key)
				if failed.Code < 400 {
					t.Fatalf("failed audit accepted: %d %s", failed.Code, failed.Body.String())
				}
				state, err := db.GetCampaign(ctx, "fault4905")
				if err != nil || state.Name != "Original" || !state.Enabled {
					t.Fatalf("partial state after failed audit: %+v %v", state, err)
				}
				var count int
				if err := raw.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_campaign_mutation_results WHERE operation=? AND request_key=?", mode, key).Scan(&count); err != nil {
					t.Fatal(err)
				}
				if count != 0 {
					t.Fatalf("receipt persisted despite rollback: %d", count)
				}
				if err := raw.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_audit_logs WHERE action=? AND target='fault4905'", action).Scan(&count); err != nil {
					t.Fatal(err)
				}
				if count != 0 {
					t.Fatalf("audit persisted despite rollback: %d", count)
				}
				if _, err := raw.ExecContext(ctx, "DROP TRIGGER reject4905"); err != nil {
					t.Fatal(err)
				}
				// Iter4907: retry from a new SQLite service after the failed
				// transaction. A rolled-back key must not poison future attempts.
				if err := db.Close(); err != nil {
					t.Fatal(err)
				}
				db, err = sqlite.Open(path)
				if err != nil {
					t.Fatal(err)
				}
				defer db.Close()
				item = handleAdminCampaignDispatch(admin.NewSQLiteReadAdminService(db), nil, "", "/api/v1/admin/campaigns/")
				success := send(item, method, endpoint, body, key)
				if success.Code != http.StatusOK {
					t.Fatalf("retry after recovery: %d %s", success.Code, success.Body.String())
				}
				replay := send(item, method, endpoint, body, key)
				if replay.Code != http.StatusOK {
					t.Fatalf("idempotent replay: %d %s", replay.Code, replay.Body.String())
				}
				if err := raw.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_campaign_mutation_results WHERE operation=? AND request_key=?", mode, key).Scan(&count); err != nil {
					t.Fatal(err)
				}
				if count != 1 {
					t.Fatalf("receipt count=%d, want 1", count)
				}
				if err := raw.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_audit_logs WHERE action=? AND target='fault4905'", action).Scan(&count); err != nil {
					t.Fatal(err)
				}
				if count != 1 {
					t.Fatalf("audit count=%d, want 1", count)
				}
			})
		}
	}
}
