package sqlite

import (
	"context"
	"testing"
)

func TestTokenDisable5074UnicodeAuditIdentityAtomic(t *testing.T) {
	for _, keyed := range []bool{false, true} {
		s := openTempStore(t)
		ctx := context.Background()
		seedToken4459(t, s, "actor5074")
		for _, actor := range []string{"operator\u0085other", "operator\u200bother", "operator\u2028other", "operator\u2029other"} {
			var err error
			if keyed {
				err = s.DisableTokenWithAuditKey(ctx, "actor5074", actor, "actor5074-key")
			} else {
				err = s.DisableTokenWithAudit(ctx, "actor5074", actor)
			}
			if err == nil {
				t.Fatalf("keyed=%v accepted actor %q", keyed, actor)
			}
		}
		var enabled, audits, receipts int
		if err := s.db.QueryRowContext(ctx, "SELECT enabled FROM faucet_tokens WHERE id='actor5074'").Scan(&enabled); err != nil {
			t.Fatal(err)
		}
		if err := s.db.QueryRowContext(ctx, "SELECT count(*) FROM admin_audit_logs WHERE action='token_disable' AND target='actor5074'").Scan(&audits); err != nil {
			t.Fatal(err)
		}
		if err := s.db.QueryRowContext(ctx, "SELECT count(*) FROM admin_token_request_results WHERE request_key='actor5074-key'").Scan(&receipts); err != nil {
			t.Fatal(err)
		}
		if enabled != 1 || audits != 0 || receipts != 0 {
			t.Fatalf("partial state: keyed=%v token=%d audit=%d receipt=%d", keyed, enabled, audits, receipts)
		}
		s.Close()
	}
}
