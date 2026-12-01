package sqlite

import (
	"context"
	"errors"
	"testing"
)

// A durable replay must not silently certify a disable after a verified
// authority binding appears. The original receipt and audit remain durable;
// only their reuse as a current success is refused.
func TestTokenDisable5090ReplayAuthorityChanged(t *testing.T) {
	for _, reason := range []string{"verified_owner_onchain", "verified_role_onchain", "legacy_import"} {
		t.Run(reason, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			id := "token5090"
			seedToken4459(t, s, id)
			if err := s.DisableTokenWithAuditKey(ctx, id, "operator", "key5090"); err != nil {
				t.Fatal(err)
			}
			// Simulate authority evidence arriving after the durable disable.
			_, err := s.db.ExecContext(ctx, `INSERT INTO token_registrations
   (id,token_id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,owner_address,status,reason,wallet_challenge_id,remote_ip,fingerprint,created_at,updated_at)
   VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, "reg5090", id, "TKN", "Token", "erc20", "", 18, "1", "", "", "approved", reason, "", "", "", "2026-01-01T00:00:00Z", "2026-01-01T00:00:00Z")
			if err != nil {
				t.Fatal(err)
			}
			err = s.DisableTokenWithAuditKey(ctx, id, "operator", "key5090")
			if reason == "legacy_import" {
				if err != nil {
					t.Fatalf("unverified replay: %v", err)
				}
			} else if !errors.Is(err, ErrAdminTokenReplayStateConflict) {
				t.Fatalf("verified replay should conflict: %v", err)
			}
			var receipts, audits, enabled int
			if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_token_request_results WHERE request_key='key5090'`).Scan(&receipts); err != nil {
				t.Fatal(err)
			}
			if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='token_disable' AND target=?`, id).Scan(&audits); err != nil {
				t.Fatal(err)
			}
			if err = s.db.QueryRowContext(ctx, `SELECT enabled FROM faucet_tokens WHERE id=?`, id).Scan(&enabled); err != nil {
				t.Fatal(err)
			}
			if receipts != 1 || audits != 1 || enabled != 0 {
				t.Fatalf("unexpected mutation receipts=%d audits=%d enabled=%d", receipts, audits, enabled)
			}
		})
	}
}

// A later owner campaign cannot be covered by an old disable receipt, even
// when the original token row remains disabled.
func TestTokenDisable5091ReplayOwnerCampaign(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id := "token5091"
	seedToken4459(t, s, id)
	if err := s.DisableTokenWithAuditKey(ctx, id, "operator", "key5091"); err != nil {
		t.Fatal(err)
	}
	// This is a deliberately adversarial imported state. Normal activation
	// rules would not permit enabling a campaign on a disabled token.
	_, err := s.db.ExecContext(ctx, `UPDATE campaigns SET enabled=1,owner_address='0x1111111111111111111111111111111111111111' WHERE token_id=?`, id)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.DisableTokenWithAuditKey(ctx, id, "operator", "key5091"); !errors.Is(err, ErrAdminTokenReplayStateConflict) {
		t.Fatalf("owner replay: %v", err)
	}
}

func TestTokenDisable5092VerifiedReplayAfterRestart(t *testing.T) {
	ctx := context.Background()
	writer := openTempStore(t)
	id := "token5092"
	seedToken4459(t, writer, id)
	if err := writer.DisableTokenWithAuditKey(ctx, id, "operator", "key5092"); err != nil {
		t.Fatal(err)
	}
	_, err := writer.db.ExecContext(ctx, `INSERT INTO token_registrations
 (id,token_id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,owner_address,status,reason,wallet_challenge_id,remote_ip,fingerprint,created_at,updated_at)
 VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, "reg5092", id, "TKN", "Token", "erc20", "", 18, "1", "", "", "approved", "verified_owner_onchain", "", "", "", "2026-01-01T00:00:00Z", "2026-01-01T00:00:00Z")
	if err != nil {
		t.Fatal(err)
	}
	var seq int
	var name, file string
	if err = writer.db.QueryRowContext(ctx, "PRAGMA database_list").Scan(&seq, &name, &file); err != nil {
		t.Fatal(err)
	}
	if err = writer.Close(); err != nil {
		t.Fatal(err)
	}
	reader, err := Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	if err = reader.DisableTokenWithAuditKey(ctx, id, "operator", "key5092"); !errors.Is(err, ErrAdminTokenReplayStateConflict) {
		t.Fatalf("reopened replay: %v", err)
	}
}
