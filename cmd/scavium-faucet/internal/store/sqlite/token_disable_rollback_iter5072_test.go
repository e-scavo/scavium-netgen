package sqlite

import (
	"context"
	"strings"
	"testing"
)

// A failed audit insert must roll back the token CAS, campaign cascade and
// keyed replay receipt together. This exercises the shared 5067 transition.
func TestTokenDisable5072AuditFailureAtomicity(t *testing.T) {
	for _, keyed := range []bool{false, true} {
		t.Run(map[bool]string{true: "keyed", false: "ordinary"}[keyed], func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			seedToken4459(t, s, "rollback5072")
			_, err := s.db.ExecContext(ctx, `CREATE TRIGGER reject_disable_audit5072 BEFORE INSERT ON admin_audit_logs WHEN NEW.action='token_disable' BEGIN SELECT RAISE(ABORT, 'reject-disable-audit'); END`)
			if err != nil {
				t.Fatal(err)
			}
			if keyed {
				err = s.DisableTokenWithAuditKey(ctx, "rollback5072", "operator", "rollback5072-key")
			} else {
				err = s.DisableTokenWithAudit(ctx, "rollback5072", "operator")
			}
			if err == nil || !strings.Contains(err.Error(), "reject-disable-audit") {
				t.Fatalf("expected injected audit failure, got %v", err)
			}
			var token, campaign, audits, receipts int
			for _, q := range []struct {
				sql string
				out *int
			}{
				{`SELECT enabled FROM faucet_tokens WHERE id='rollback5072'`, &token},
				{`SELECT enabled FROM campaigns WHERE id='rollback5072-campaign'`, &campaign},
				{`SELECT count(*) FROM admin_audit_logs WHERE action='token_disable' AND target='rollback5072'`, &audits},
				{`SELECT count(*) FROM admin_token_request_results WHERE request_key='rollback5072-key'`, &receipts},
			} {
				if err := s.db.QueryRowContext(ctx, q.sql).Scan(q.out); err != nil {
					t.Fatal(err)
				}
			}
			if token != 1 || campaign != 1 || audits != 0 || receipts != 0 {
				t.Fatalf("partial write: token=%d campaign=%d audits=%d receipts=%d", token, campaign, audits, receipts)
			}
			if _, err := s.db.ExecContext(ctx, `DROP TRIGGER reject_disable_audit5072`); err != nil {
				t.Fatal(err)
			}
			if keyed {
				err = s.DisableTokenWithAuditKey(ctx, "rollback5072", "operator", "rollback5072-key")
			} else {
				err = s.DisableTokenWithAudit(ctx, "rollback5072", "operator")
			}
			if err != nil {
				t.Fatalf("retry after rollback: %v", err)
			}
		})
	}
}
