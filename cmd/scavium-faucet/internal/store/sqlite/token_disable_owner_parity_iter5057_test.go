package sqlite

import (
	"context"
	"errors"
	"testing"
)

// TestTokenDisable5057OwnerNormalization certifies that a padded zero address
// is not mistaken for owner authority, while a nonzero owner remains fenced.
// Both durable and ordinary entry points must make the same decision.
func TestTokenDisable5057OwnerNormalization(t *testing.T) {
	for _, keyed := range []bool{false, true} {
		for _, tc := range []struct {
			name, owner string
			blocked     bool
		}{
			{"padded_zero", " 0x0000000000000000000000000000000000000000 ", false},
			{"padded_owner", " 0x1111111111111111111111111111111111111111 ", true},
		} {
			t.Run(tc.name+map[bool]string{true: "_keyed", false: "_ordinary"}[keyed], func(t *testing.T) {
				s := openTempStore(t)
				defer s.Close()
				ctx := context.Background()
				id := "owner5057"
				seedToken4459(t, s, id)
				if _, err := s.db.ExecContext(ctx, `UPDATE campaigns SET owner_address=? WHERE token_id=?`, tc.owner, id); err != nil {
					t.Fatal(err)
				}
				var err error
				if keyed {
					err = s.DisableTokenWithAuditKey(ctx, id, "operator", "owner5057-key")
				} else {
					err = s.DisableTokenWithAudit(ctx, id, "operator")
				}
				if tc.blocked && !errors.Is(err, ErrTokenDisableAuthorityConflict) {
					t.Fatalf("expected authority refusal: %v", err)
				}
				if !tc.blocked && err != nil {
					t.Fatalf("expected ordinary cascade: %v", err)
				}
				var enabled, audits int
				if err := s.db.QueryRowContext(ctx, `SELECT enabled FROM faucet_tokens WHERE id=?`, id).Scan(&enabled); err != nil {
					t.Fatal(err)
				}
				if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='token_disable' AND target=?`, id).Scan(&audits); err != nil {
					t.Fatal(err)
				}
				if tc.blocked && (enabled != 1 || audits != 0) {
					t.Fatalf("partial refusal: enabled=%d audits=%d", enabled, audits)
				}
				if !tc.blocked && (enabled != 0 || audits != 1) {
					t.Fatalf("missing cascade: enabled=%d audits=%d", enabled, audits)
				}
			})
		}
	}
}
