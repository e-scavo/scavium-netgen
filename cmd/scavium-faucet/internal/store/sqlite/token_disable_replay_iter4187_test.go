package sqlite

import (
	"context"
	"testing"
	"time"
)

func TestTokenDisable4187ReplayRejectsReenabledState(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := formatTime(time.Now().UTC())
	_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES ('token4187','TOK','Token','native','',18,'1','0',1,'','admin','',?,?)`, now, now)
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO campaigns (id,name,token_id,scope,enabled,created_at,updated_at) VALUES ('campaign4187','Campaign','token4187','public',1,?,?)`, now, now)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.DisableTokenWithAuditKey(ctx, "token4187", "admin", "key4187"); err != nil {
		t.Fatal(err)
	}
	if err = s.DisableTokenWithAuditKey(ctx, "token4187", "admin", "key4187"); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE faucet_tokens SET enabled=1 WHERE id='token4187'`); err != nil {
		t.Fatal(err)
	}
	if err = s.DisableTokenWithAuditKey(ctx, "token4187", "admin", "key4187"); err == nil {
		t.Fatal("stale replay returned success after token reenable")
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE faucet_tokens SET enabled=0 WHERE id='token4187'`); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE campaigns SET enabled=1 WHERE id='campaign4187'`); err != nil {
		t.Fatal(err)
	}
	if err = s.DisableTokenWithAuditKey(ctx, "token4187", "admin", "key4187"); err == nil {
		t.Fatal("stale replay returned success after campaign reenable")
	}
}

// Iter5020: an idempotency receipt is not sufficient when its audit trail is
// missing. A replay must fail closed instead of claiming an unaudited success.
func TestTokenDisable5020ReplayRequiresOriginalAudit(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := formatTime(time.Now().UTC())
	_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES ('token5020','TOK','Token','native','',18,'1','0',1,'','admin','',?,?)`, now, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.DisableTokenWithAuditKey(ctx, "token5020", "admin", "key5020"); err != nil {
		t.Fatal(err)
	}
	if err := s.DisableTokenWithAuditKey(ctx, "token5020", "admin", "key5020"); err != nil {
		t.Fatalf("initial replay: %v", err)
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM admin_audit_logs WHERE target='token5020' AND action='token_disable'`); err != nil {
		t.Fatal(err)
	}
	if err := s.DisableTokenWithAuditKey(ctx, "token5020", "admin", "key5020"); err != ErrAdminTokenReplayStateConflict {
		t.Fatalf("missing audit replay: %v", err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_token_request_results WHERE actor='admin' AND request_key='key5020'`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("receipt mutated: %d %v", count, err)
	}
}

// Iter5021: replay is tied to the exact original audit identity and version;
// changing either must not make a historical receipt appear valid.
func TestTokenDisable5021ReplayRejectsAlteredAudit(t *testing.T) {
	for _, field := range []string{"actor", "created_at"} {
		t.Run(field, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			now := formatTime(time.Now().UTC())
			_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES ('token5021','TOK','Token','native','',18,'1','0',1,'','admin','',?,?)`, now, now)
			if err != nil {
				t.Fatal(err)
			}
			if err := s.DisableTokenWithAuditKey(ctx, "token5021", "admin", "key5021"); err != nil {
				t.Fatal(err)
			}
			var query string
			if field == "actor" {
				query = `UPDATE admin_audit_logs SET actor='other' WHERE target='token5021' AND action='token_disable'`
			} else {
				query = `UPDATE admin_audit_logs SET created_at='2000-01-01T00:00:00Z' WHERE target='token5021' AND action='token_disable'`
			}
			if _, err := s.db.ExecContext(ctx, query); err != nil {
				t.Fatal(err)
			}
			if err := s.DisableTokenWithAuditKey(ctx, "token5021", "admin", "key5021"); err != ErrAdminTokenReplayStateConflict {
				t.Fatalf("altered %s replay: %v", field, err)
			}
		})
	}
}

// Iter5023: a receipt must not replay against a forged audit detail, even
// when the audit identity and timestamp still match the original transaction.
func TestTokenDisable5023ReplayRejectsCorruptCascadeAudit(t *testing.T) {
	for _, detail := range []string{"", "dependent_campaigns_disabled=-1", "dependent_campaigns_disabled=01", "dependent_campaigns_disabled=invalid", "other=0"} {
		t.Run(detail, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			now := formatTime(time.Now().UTC())
			_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES ('token5023','TOK','Token','native','',18,'1','0',1,'','admin','',?,?)`, now, now)
			if err != nil {
				t.Fatal(err)
			}
			if err := s.DisableTokenWithAuditKey(ctx, "token5023", "admin", "key5023"); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE admin_audit_logs SET detail=? WHERE target='token5023' AND action='token_disable'`, detail); err != nil {
				t.Fatal(err)
			}
			if err := s.DisableTokenWithAuditKey(ctx, "token5023", "admin", "key5023"); err != ErrAdminTokenReplayStateConflict {
				t.Fatalf("corrupt audit detail accepted: %v", err)
			}
		})
	}
}

// Iter5024: duplicated audit evidence is ambiguous and must fail closed.
func TestTokenDisable5024ReplayRejectsDuplicateAudit(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := formatTime(time.Now().UTC())
	_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES ('token5024','TOK','Token','native','',18,'1','0',1,'','admin','',?,?)`, now, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.DisableTokenWithAuditKey(ctx, "token5024", "admin", "key5024"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO admin_audit_logs(action,actor,target,detail,created_at) SELECT action,actor,target,detail,created_at FROM admin_audit_logs WHERE target='token5024' AND action='token_disable'`); err != nil {
		t.Fatal(err)
	}
	if err := s.DisableTokenWithAuditKey(ctx, "token5024", "admin", "key5024"); err != ErrAdminTokenReplayStateConflict {
		t.Fatalf("duplicate audit accepted: %v", err)
	}
}

// Iter5027: well-formed audit counts still require matching durable campaign
// versions. The replay must fail closed if the audit is inflated or if a
// previously cascaded campaign loses its original version.
func TestTokenDisable5027ReplayRequiresCascadeEvidence(t *testing.T) {
	for _, mutation := range []string{"inflated_audit", "deflated_audit", "altered_campaign_version"} {
		t.Run(mutation, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			now := formatTime(time.Now().UTC())
			if _, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES ('token5027','TOK','Token','native','',18,'1','0',1,'','admin','',?,?)`, now, now); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `INSERT INTO campaigns (id,name,token_id,scope,enabled,created_at,updated_at) VALUES ('campaign5027','Campaign','token5027','public',1,?,?)`, now, now); err != nil {
				t.Fatal(err)
			}
			if err := s.DisableTokenWithAuditKey(ctx, "token5027", "admin", "key5027"); err != nil {
				t.Fatal(err)
			}
			if err := s.DisableTokenWithAuditKey(ctx, "token5027", "admin", "key5027"); err != nil {
				t.Fatalf("baseline replay: %v", err)
			}
			var err error
			if mutation == "inflated_audit" {
				_, err = s.db.ExecContext(ctx, `UPDATE admin_audit_logs SET detail='dependent_campaigns_disabled=2' WHERE target='token5027' AND action='token_disable'`)
			} else if mutation == "deflated_audit" {
				_, err = s.db.ExecContext(ctx, `UPDATE admin_audit_logs SET detail='dependent_campaigns_disabled=0' WHERE target='token5027' AND action='token_disable'`)
			} else {
				_, err = s.db.ExecContext(ctx, `UPDATE campaigns SET updated_at='2000-01-01T00:00:00Z' WHERE id='campaign5027'`)
			}
			if err != nil {
				t.Fatal(err)
			}
			if err := s.DisableTokenWithAuditKey(ctx, "token5027", "admin", "key5027"); err != ErrAdminTokenReplayStateConflict {
				t.Fatalf("%s replay: %v", mutation, err)
			}
		})
	}
}
