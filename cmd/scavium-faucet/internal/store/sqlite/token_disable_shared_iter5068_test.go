package sqlite

import (
	"context"
	"testing"
)

// TestTokenDisable5068SharedTransition ensures both public entry points use
// identical timestamp, cascade and audit semantics. The keyed receipt must
// carry that same committed timestamp; unkeyed calls must not write receipts.
func TestTokenDisable5068SharedTransition(t *testing.T) {
	for _, keyed := range []bool{false, true} {
		name := "ordinary"
		if keyed {
			name = "keyed"
		}
		t.Run(name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			id := "shared5068"
			seedToken4459(t, s, id)
			var err error
			if keyed {
				err = s.DisableTokenWithAuditKey(ctx, id, "operator", "shared5068-key")
			} else {
				err = s.DisableTokenWithAudit(ctx, id, "operator")
			}
			if err != nil {
				t.Fatal(err)
			}
			var tokenAt, campaignAt, auditAt, detail string
			if err := s.db.QueryRowContext(ctx, `SELECT updated_at FROM faucet_tokens WHERE id=?`, id).Scan(&tokenAt); err != nil {
				t.Fatal(err)
			}
			if err := s.db.QueryRowContext(ctx, `SELECT updated_at FROM campaigns WHERE id=?`, id+"-campaign").Scan(&campaignAt); err != nil {
				t.Fatal(err)
			}
			if err := s.db.QueryRowContext(ctx, `SELECT created_at,detail FROM admin_audit_logs WHERE action='token_disable' AND target=?`, id).Scan(&auditAt, &detail); err != nil {
				t.Fatal(err)
			}
			if tokenAt != campaignAt || tokenAt != auditAt || detail != "dependent_campaigns_disabled=1" {
				t.Fatalf("divergent cascade: token=%s campaign=%s audit=%s detail=%q", tokenAt, campaignAt, auditAt, detail)
			}
			var receipts int
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_token_request_results WHERE request_key='shared5068-key'`).Scan(&receipts); err != nil {
				t.Fatal(err)
			}
			if keyed {
				if receipts != 1 {
					t.Fatalf("keyed receipts=%d", receipts)
				}
				var receiptAt string
				if err := s.db.QueryRowContext(ctx, `SELECT created_at FROM admin_token_request_results WHERE request_key='shared5068-key'`).Scan(&receiptAt); err != nil {
					t.Fatal(err)
				}
				if receiptAt != tokenAt {
					t.Fatalf("receipt version=%s token=%s", receiptAt, tokenAt)
				}
				if err := s.DisableTokenWithAuditKey(ctx, id, "operator", "shared5068-key"); err != nil {
					t.Fatalf("durable replay: %v", err)
				}
			} else if receipts != 0 {
				t.Fatalf("ordinary disable wrote %d receipts", receipts)
			}
		})
	}
}
