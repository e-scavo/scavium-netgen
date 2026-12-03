package sqlite

import (
	"context"
	"errors"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/abuse"
)

func TestBlocklist5907KeyedReplayRequiresOriginalAudit(t *testing.T) {
	for _, tc := range []struct{ name, mutation string }{
		{"deleted", `DELETE FROM admin_audit_logs WHERE action='blocklist_add' AND actor='operator'`},
		{"actor_changed", `UPDATE admin_audit_logs SET actor='other' WHERE action='blocklist_add' AND actor='operator'`},
		{"duplicated", `INSERT INTO admin_audit_logs(action,actor,target,detail,created_at) SELECT action,actor,target,detail,created_at FROM admin_audit_logs WHERE action='blocklist_add' AND actor='operator'`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			s := openTempStore(t)
			defer s.Close()
			if err := s.AdminBlocklistWithAuditKey(ctx, true, abuse.KeyTypeIP, "2001:db8::5907", "risk", "operator", "add5907"); err != nil {
				t.Fatal(err)
			}
			if err := s.AdminBlocklistWithAuditKey(ctx, true, abuse.KeyTypeIP, "2001:0db8:0:0:0:0:0:5907", "risk", "operator", "add5907"); err != nil {
				t.Fatalf("valid replay: %v", err)
			}
			if _, err := s.db.ExecContext(ctx, tc.mutation); err != nil {
				t.Fatal(err)
			}
			if err := s.AdminBlocklistWithAuditKey(ctx, true, abuse.KeyTypeIP, "2001:db8::5907", "risk", "operator", "add5907"); !errors.Is(err, ErrBlocklistReplayStateConflict) {
				t.Fatalf("lost/ambiguous audit accepted: %v", err)
			}
			blocked, _, err := s.IsBlocked(ctx, abuse.KeyTypeIP, "2001:db8::5907")
			if err != nil || !blocked {
				t.Fatalf("replay modified block: %v %v", blocked, err)
			}
		})
	}
}

func TestBlocklist5908KeyedRemovalRequiresOriginalAudit(t *testing.T) {
	ctx := context.Background()
	s := openTempStore(t)
	defer s.Close()
	if err := s.AdminBlocklistWithAuditKey(ctx, false, abuse.KeyTypeIP, "2001:db8::5908", "", "operator", "remove5908"); err != nil {
		t.Fatal(err)
	}
	if err := s.AdminBlocklistWithAuditKey(ctx, false, abuse.KeyTypeIP, "2001:db8::5908", "", "operator", "remove5908"); err != nil {
		t.Fatalf("valid replay: %v", err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE admin_audit_logs SET detail='fingerprint' WHERE action='blocklist_remove' AND actor='operator'`); err != nil {
		t.Fatal(err)
	}
	if err := s.AdminBlocklistWithAuditKey(ctx, false, abuse.KeyTypeIP, "2001:db8::5908", "", "operator", "remove5908"); !errors.Is(err, ErrBlocklistReplayStateConflict) {
		t.Fatalf("replayed with corrupted audit: %v", err)
	}
}
