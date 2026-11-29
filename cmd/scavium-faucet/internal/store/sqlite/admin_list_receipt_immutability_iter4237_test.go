package sqlite

import (
	"context"
	"strings"
	"testing"
)

func TestAdminListReceipt4237ImmutableAndReplayGuard(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, table := range []string{"admin_blocklist_request_results", "admin_allowlist_request_results"} {
		var insert string
		if table == "admin_blocklist_request_results" {
			insert = `INSERT INTO admin_blocklist_request_results(actor,request_key,request_hash,operation,key_type,key_value,result_reason,created_at) VALUES('admin','key4237','hash','blocklist_add','ip','192.0.2.7','reason','2026-11-28T00:00:00Z')`
		} else {
			insert = `INSERT INTO admin_allowlist_request_results(actor,request_key,request_hash,campaign_id,address,note,created_at) VALUES('admin','key4237','hash','campaign4237','0x0000000000000000000000000000000000004237','note','2026-11-28T00:00:00Z')`
		}
		if _, err := s.db.ExecContext(ctx, insert); err != nil {
			t.Fatalf("%s insert: %v", table, err)
		}
		for _, q := range []string{
			`UPDATE ` + table + ` SET request_hash='modified' WHERE actor='admin' AND request_key='key4237'`,
			`DELETE FROM ` + table + ` WHERE actor='admin' AND request_key='key4237'`,
		} {
			if _, err := s.db.ExecContext(ctx, q); err == nil || !strings.Contains(err.Error(), "immutable") && !strings.Contains(err.Error(), "cannot be pruned") {
				t.Fatalf("%s mutation should be rejected, got %v", table, err)
			}
		}
		if _, err := s.db.ExecContext(ctx, insert); err == nil {
			t.Fatalf("%s reused key should remain reserved", table)
		}
		var n int
		if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM `+table+` WHERE actor='admin' AND request_key='key4237' AND request_hash='hash'`).Scan(&n); err != nil || n != 1 {
			t.Fatalf("%s receipt changed: %d %v", table, n, err)
		}
	}
}

func TestAdminListReceipt4238MigrationReapplyKeepsGuards(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	if err := s.Migrate(ctx); err != nil {
		t.Fatalf("reapply migration: %v", err)
	}
	for _, table := range []string{"admin_blocklist_request_results", "admin_allowlist_request_results"} {
		var n int
		err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM sqlite_master WHERE type='trigger' AND tbl_name=? AND (name LIKE '%no_update' OR name LIKE '%no_delete')`, table).Scan(&n)
		if err != nil || n != 2 {
			t.Fatalf("%s expected 2 durable guards, got %d: %v", table, n, err)
		}
	}
}
