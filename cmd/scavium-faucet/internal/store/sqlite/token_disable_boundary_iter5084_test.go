package sqlite

import (
	"context"
	"testing"
)

func TestTokenDisable5084AmbiguousIDDirectSQLite(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, id := range []string{"a\nb", "a\u200bb", "a\u2028b", "a\x00b"} {
		if err := s.DisableTokenWithAudit(ctx, id, "operator"); err == nil {
			t.Errorf("unkeyed accepted %q", id)
		}
		if err := s.DisableTokenWithAuditKey(ctx, id, "operator", "key-5084"); err == nil {
			t.Errorf("keyed accepted %q", id)
		}
	}
	var audits, receipts int
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_audit_logs WHERE action='token_disable'").Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_token_request_results WHERE request_key='key-5084'").Scan(&receipts); err != nil {
		t.Fatal(err)
	}
	if audits != 0 || receipts != 0 {
		t.Fatalf("invalid IDs produced audit=%d receipt=%d", audits, receipts)
	}
}
