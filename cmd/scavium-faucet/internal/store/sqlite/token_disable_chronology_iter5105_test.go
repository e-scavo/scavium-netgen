package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"
)

// Invalid imported chronology must fail before token, campaign, audit or
// receipt mutation. Both public paths use the same preflight.
func TestTokenDisable5105RejectsInvalidPreexistingChronology(t *testing.T) {
	for _, keyed := range []bool{false, true} {
		for _, target := range []string{"token", "active_campaign", "disabled_campaign"} {
			t.Run(target+map[bool]string{true: "_keyed", false: "_ordinary"}[keyed], func(t *testing.T) {
				s := openTempStore(t)
				defer s.Close()
				ctx := context.Background()
				id := "token5105"
				seedToken4459(t, s, id)
				future := formatTime(time.Now().UTC().Add(72 * time.Hour))
				var err error
				switch target {
				case "token":
					_, err = s.db.ExecContext(ctx, `UPDATE faucet_tokens SET created_at=? WHERE id=?`, future, id)
				case "active_campaign":
					_, err = s.db.ExecContext(ctx, `UPDATE campaigns SET created_at=? WHERE token_id=?`, future, id)
				case "disabled_campaign":
					_, err = s.db.ExecContext(ctx, `UPDATE campaigns SET enabled=0,created_at=? WHERE token_id=?`, future, id)
				}
				if err != nil {
					t.Fatal(err)
				}
				if keyed {
					err = s.DisableTokenWithAuditKey(ctx, id, "operator", "key5105")
				} else {
					err = s.DisableTokenWithAudit(ctx, id, "operator")
				}
				if !errors.Is(err, ErrTokenDisableChronologyConflict) {
					t.Fatalf("invalid chronology accepted: %v", err)
				}
				var enabled, audits, receipts int
				if err = s.db.QueryRowContext(ctx, `SELECT enabled FROM faucet_tokens WHERE id=?`, id).Scan(&enabled); err != nil {
					t.Fatal(err)
				}
				if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target=?`, id).Scan(&audits); err != nil {
					t.Fatal(err)
				}
				if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_token_request_results WHERE request_key='key5105'`).Scan(&receipts); err != nil {
					t.Fatal(err)
				}
				if enabled != 1 || audits != 0 || receipts != 0 {
					t.Fatalf("partial write enabled=%d audits=%d receipts=%d", enabled, audits, receipts)
				}
			})
		}
	}
}

// Noncanonical timestamps can compare equal after parsing but cannot be
// certified as exact SQLite TEXT versions by a durable receipt.
func TestTokenDisable5107RejectsNoncanonicalChronology(t *testing.T) {
	for _, target := range []string{"token", "campaign"} {
		t.Run(target, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			id := "token5107"
			seedToken4459(t, s, id)
			var err error
			if target == "token" {
				_, err = s.db.ExecContext(ctx, `UPDATE faucet_tokens SET updated_at='2026-01-01T00:00:00+00:00' WHERE id=?`, id)
			} else {
				_, err = s.db.ExecContext(ctx, `UPDATE campaigns SET updated_at='2026-01-01T00:00:00+00:00' WHERE token_id=?`, id)
			}
			if err != nil {
				t.Fatal(err)
			}
			if err = s.DisableTokenWithAuditKey(ctx, id, "operator", "key5107"); !errors.Is(err, ErrTokenDisableChronologyConflict) {
				t.Fatalf("noncanonical timestamp accepted: %v", err)
			}
		})
	}
}
