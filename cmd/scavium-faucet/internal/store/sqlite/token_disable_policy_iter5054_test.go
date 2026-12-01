package sqlite

import (
	"context"
	"errors"
	"testing"
)

// TestTokenDisable5054PolicyMatrix exercises the entire ordinary disable
// transition, not just its authorization predicate: token, dependent campaign,
// audit and durable receipt must agree for both entry points.
func TestTokenDisable5054PolicyMatrix(t *testing.T) {
	for _, keyed := range []bool{false, true} {
		name := "unkeyed"
		if keyed {
			name = "keyed"
		}
		t.Run(name+"_ordinary_cascade", func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			id := "policy5054"
			seedToken4459(t, s, id)
			var err error
			if keyed {
				err = s.DisableTokenWithAuditKey(ctx, id, "operator", "policy5054-key")
			} else {
				err = s.DisableTokenWithAudit(ctx, id, "operator")
			}
			if err != nil {
				t.Fatal(err)
			}
			var token, campaign, audits, receipts int
			for _, q := range []struct {
				sql string
				out *int
			}{
				{`SELECT enabled FROM faucet_tokens WHERE id='policy5054'`, &token},
				{`SELECT enabled FROM campaigns WHERE id='policy5054-campaign'`, &campaign},
				{`SELECT COUNT(*) FROM admin_audit_logs WHERE action='token_disable' AND target='policy5054'`, &audits},
				{`SELECT COUNT(*) FROM admin_token_request_results WHERE request_key='policy5054-key'`, &receipts},
			} {
				if err := s.db.QueryRowContext(ctx, q.sql).Scan(q.out); err != nil {
					t.Fatal(err)
				}
			}
			wantReceipt := 0
			if keyed {
				wantReceipt = 1
			}
			if token != 0 || campaign != 0 || audits != 1 || receipts != wantReceipt {
				t.Fatalf("inconsistent cascade: token=%d campaign=%d audits=%d receipts=%d", token, campaign, audits, receipts)
			}
		})
		t.Run(name+"_owner_authority", func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			id := "policy5054"
			seedToken4459(t, s, id)
			if _, err := s.db.ExecContext(ctx, `UPDATE campaigns SET owner_address='0x1111111111111111111111111111111111111111' WHERE token_id=?`, id); err != nil {
				t.Fatal(err)
			}
			var err error
			if keyed {
				err = s.DisableTokenWithAuditKey(ctx, id, "operator", "policy5054-owner")
			} else {
				err = s.DisableTokenWithAudit(ctx, id, "operator")
			}
			if !errors.Is(err, ErrTokenDisableAuthorityConflict) {
				t.Fatalf("expected owner authority conflict: %v", err)
			}
			var token, campaign, audits, receipts int
			for _, q := range []struct {
				sql string
				out *int
			}{
				{`SELECT enabled FROM faucet_tokens WHERE id='policy5054'`, &token},
				{`SELECT enabled FROM campaigns WHERE id='policy5054-campaign'`, &campaign},
				{`SELECT COUNT(*) FROM admin_audit_logs WHERE action='token_disable' AND target='policy5054'`, &audits},
				{`SELECT COUNT(*) FROM admin_token_request_results WHERE request_key='policy5054-owner'`, &receipts},
			} {
				if err := s.db.QueryRowContext(ctx, q.sql).Scan(q.out); err != nil {
					t.Fatal(err)
				}
			}
			if token != 1 || campaign != 1 || audits != 0 || receipts != 0 {
				t.Fatalf("partial authority refusal: token=%d campaign=%d audits=%d receipts=%d", token, campaign, audits, receipts)
			}
		})
	}
}
