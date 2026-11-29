package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"
)

func seedToken4459(t *testing.T, s *Store, id string) {
	t.Helper()
	now := formatTime(time.Now().UTC())
	_, err := s.db.ExecContext(context.Background(), `INSERT INTO faucet_tokens(id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES(?,'TOK','Token','native','',18,'1','0',1,'','admin','',?,?)`, id, now, now)
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.db.ExecContext(context.Background(), `INSERT INTO campaigns(id,name,token_id,scope,enabled,created_at,updated_at) VALUES(?,'Dependent',?,'public',1,?,?)`, id+"-campaign", id, now, now)
	if err != nil {
		t.Fatal(err)
	}
}

func TestToken4459DisableCascadeAuditReceiptAtomic(t *testing.T) {
	for _, failure := range []string{"cascade", "audit", "receipt"} {
		t.Run(failure, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			id := "token4459"
			seedToken4459(t, s, id)
			trigger := ""
			switch failure {
			case "cascade":
				trigger = `CREATE TRIGGER reject4459 BEFORE UPDATE OF enabled ON campaigns WHEN NEW.enabled=0 BEGIN SELECT RAISE(ABORT,'cascade blocked'); END`
			case "audit":
				trigger = `CREATE TRIGGER reject4459 BEFORE INSERT ON admin_audit_logs WHEN NEW.action='token_disable' BEGIN SELECT RAISE(ABORT,'audit blocked'); END`
			case "receipt":
				trigger = `CREATE TRIGGER reject4459 BEFORE INSERT ON admin_token_request_results BEGIN SELECT RAISE(ABORT,'receipt blocked'); END`
			}
			if _, err := s.db.ExecContext(ctx, trigger); err != nil {
				t.Fatal(err)
			}
			if err := s.DisableTokenWithAuditKey(ctx, id, "operator", "key4459"); err == nil {
				t.Fatal("expected injected failure")
			}
			var tokenEnabled, campaignEnabled, audits, receipts int
			check := func(wantToken, wantCampaign, wantAudit, wantReceipt int) {
				t.Helper()
				for _, q := range []struct {
					sql string
					out *int
				}{
					{`SELECT enabled FROM faucet_tokens WHERE id='token4459'`, &tokenEnabled},
					{`SELECT enabled FROM campaigns WHERE id='token4459-campaign'`, &campaignEnabled},
					{`SELECT COUNT(*) FROM admin_audit_logs WHERE action='token_disable' AND target='token4459'`, &audits},
					{`SELECT COUNT(*) FROM admin_token_request_results WHERE request_key='key4459'`, &receipts},
				} {
					if err := s.db.QueryRowContext(ctx, q.sql).Scan(q.out); err != nil {
						t.Fatal(err)
					}
				}
				if tokenEnabled != wantToken || campaignEnabled != wantCampaign || audits != wantAudit || receipts != wantReceipt {
					t.Fatalf("token=%d campaign=%d audits=%d receipts=%d; expected %d %d %d %d", tokenEnabled, campaignEnabled, audits, receipts, wantToken, wantCampaign, wantAudit, wantReceipt)
				}
			}
			check(1, 1, 0, 0)
			if _, err := s.db.ExecContext(ctx, `DROP TRIGGER reject4459`); err != nil {
				t.Fatal(err)
			}
			if err := s.DisableTokenWithAuditKey(ctx, id, "operator", "key4459"); err != nil {
				t.Fatal(err)
			}
			check(0, 0, 1, 1)
			if err := s.DisableTokenWithAuditKey(ctx, id, "operator", "key4459"); err != nil {
				t.Fatal(err)
			}
			check(0, 0, 1, 1)
		})
	}
}

func TestToken4460DisableReceiptRejectsReactivatedDependentCampaign(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id := "token4460"
	seedToken4459(t, s, id)
	if err := s.DisableTokenWithAuditKey(ctx, id, "operator", "key4460"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE campaigns SET enabled=1 WHERE id=?`, id+"-campaign"); err != nil {
		t.Fatal(err)
	}
	if err := s.DisableTokenWithAuditKey(ctx, id, "operator", "key4460"); !errors.Is(err, ErrAdminTokenReplayStateConflict) {
		t.Fatalf("expected replay conflict, got %v", err)
	}
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='token_disable' AND target=?`, id).Scan(&n); err != nil || n != 1 {
		t.Fatalf("audit count %d %v", n, err)
	}
}

// The legacy no-key path must preserve the same rollback guarantees as the
// keyed path, including the dependent-campaign cascade.
func TestToken4461LegacyDisableCascadeFailureRollsBack(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id := "token4461"
	seedToken4459(t, s, id)
	if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER reject4461 BEFORE UPDATE OF enabled ON campaigns WHEN NEW.enabled=0 BEGIN SELECT RAISE(ABORT,'cascade blocked'); END`); err != nil {
		t.Fatal(err)
	}
	if err := s.DisableTokenWithAudit(ctx, id, "operator"); err == nil {
		t.Fatal("expected cascade failure")
	}
	var enabled, campaign, audit int
	for _, q := range []struct {
		sql string
		out *int
	}{
		{`SELECT enabled FROM faucet_tokens WHERE id='token4461'`, &enabled},
		{`SELECT enabled FROM campaigns WHERE id='token4461-campaign'`, &campaign},
		{`SELECT COUNT(*) FROM admin_audit_logs WHERE action='token_disable' AND target='token4461'`, &audit},
	} {
		if err := s.db.QueryRowContext(ctx, q.sql).Scan(q.out); err != nil {
			t.Fatal(err)
		}
	}
	if enabled != 1 || campaign != 1 || audit != 0 {
		t.Fatalf("partial legacy mutation token=%d campaign=%d audit=%d", enabled, campaign, audit)
	}
	if _, err := s.db.ExecContext(ctx, `DROP TRIGGER reject4461`); err != nil {
		t.Fatal(err)
	}
	if err := s.DisableTokenWithAudit(ctx, id, "operator"); err != nil {
		t.Fatal(err)
	}
	if err := s.DisableTokenWithAudit(ctx, id, "operator"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected repeat not found, got %v", err)
	}
}
