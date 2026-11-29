package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestToken4502CascadeReplayRejectsLaterDisabledCampaignMutation(t *testing.T) {
	for _, mode := range []string{"reactivate-and-disable", "edit-disabled"} {
		t.Run(mode, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			id := "token4502"
			seedToken4459(t, s, id)
			if err := s.DisableTokenWithAuditKey(ctx, id, "admin", "key4502"); err != nil {
				t.Fatal(err)
			}
			if err := s.DisableTokenWithAuditKey(ctx, id, "admin", "key4502"); err != nil {
				t.Fatalf("immediate replay: %v", err)
			}
			future := formatTime(time.Now().UTC().Add(24 * time.Hour))
			if mode == "reactivate-and-disable" {
				if _, err := s.db.ExecContext(ctx, `UPDATE campaigns SET enabled=1,updated_at=? WHERE id=?`, future, id+"-campaign"); err != nil {
					t.Fatal(err)
				}
				if _, err := s.db.ExecContext(ctx, `UPDATE campaigns SET enabled=0,updated_at=? WHERE id=?`, future, id+"-campaign"); err != nil {
					t.Fatal(err)
				}
			} else {
				if _, err := s.db.ExecContext(ctx, `UPDATE campaigns SET name='changed',updated_at=? WHERE id=?`, future, id+"-campaign"); err != nil {
					t.Fatal(err)
				}
			}
			if err := s.DisableTokenWithAuditKey(ctx, id, "admin", "key4502"); !errors.Is(err, ErrAdminTokenReplayStateConflict) {
				t.Fatalf("stale replay: %v", err)
			}
			var count int
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='token_disable' AND target=?`, id).Scan(&count); err != nil || count != 1 {
				t.Fatalf("audits %d %v", count, err)
			}
		})
	}
}
