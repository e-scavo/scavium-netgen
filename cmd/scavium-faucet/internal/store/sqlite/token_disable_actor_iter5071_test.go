package sqlite

import (
	"context"
	"testing"
)

func TestTokenDisable5071DirectAuditActorBoundary(t *testing.T) {
	for _, keyed := range []bool{false, true} {
		s := openTempStore(t)
		ctx := context.Background()
		seedToken4459(t, s, "actor5071")
		for _, actor := range []string{"op\nadmin", "op\radmin", "op\x00admin", "op\x7fadmin", " "} {
			var err error
			if keyed {
				err = s.DisableTokenWithAuditKey(ctx, "actor5071", actor, "actor5071-key")
			} else {
				err = s.DisableTokenWithAudit(ctx, "actor5071", actor)
			}
			if err == nil {
				t.Errorf("keyed=%v actor=%q accepted", keyed, actor)
			}
		}
		var enabled, audits, receipts int
		if err := s.db.QueryRowContext(ctx, `SELECT enabled FROM faucet_tokens WHERE id='actor5071'`).Scan(&enabled); err != nil {
			t.Fatal(err)
		}
		if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM admin_audit_logs WHERE action='token_disable' AND target='actor5071'`).Scan(&audits); err != nil {
			t.Fatal(err)
		}
		if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM admin_token_request_results WHERE request_key='actor5071-key'`).Scan(&receipts); err != nil {
			t.Fatal(err)
		}
		if enabled != 1 || audits != 0 || receipts != 0 {
			t.Fatalf("keyed=%v state enabled=%d audits=%d receipts=%d", keyed, enabled, audits, receipts)
		}
		s.Close()
	}
}
