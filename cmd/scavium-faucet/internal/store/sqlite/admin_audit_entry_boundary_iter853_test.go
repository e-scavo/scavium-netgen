package sqlite

import (
	"context"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestAppendAdminAudit853RejectsInvalidBoundaryAndIdentity(t *testing.T) {
	healthy := openTempStore(t)
	defer healthy.Close()
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	tests := []struct {
		name  string
		store *Store
		ctx   context.Context
		entry domain.AdminAuditEntry
	}{
		{"nil-store", nil, context.Background(), domain.AdminAuditEntry{Action: "test", Actor: "admin"}},
		{"uninitialized-store", &Store{}, context.Background(), domain.AdminAuditEntry{Action: "test", Actor: "admin"}},
		{"nil-context", healthy, nil, domain.AdminAuditEntry{Action: "test", Actor: "admin"}},
		{"cancelled-context", healthy, cancelled, domain.AdminAuditEntry{Action: "test", Actor: "admin"}},
		{"empty-action", healthy, context.Background(), domain.AdminAuditEntry{Action: "  ", Actor: "admin"}},
		{"empty-actor", healthy, context.Background(), domain.AdminAuditEntry{Action: "test", Actor: "  "}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var before, after int
			if err := healthy.db.QueryRowContext(context.Background(), "SELECT COUNT(*) FROM admin_audit_logs").Scan(&before); err != nil {
				t.Fatal(err)
			}
			if err := tc.store.AppendAdminAudit(tc.ctx, tc.entry); err == nil {
				t.Fatal("invalid audit write accepted")
			}
			if err := healthy.db.QueryRowContext(context.Background(), "SELECT COUNT(*) FROM admin_audit_logs").Scan(&after); err != nil {
				t.Fatal(err)
			}
			if after != before {
				t.Fatalf("audit rows changed: %d -> %d", before, after)
			}
		})
	}
}

func TestAppendAdminAudit853NormalizesIdentity(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	if err := s.AppendAdminAudit(context.Background(), domain.AdminAuditEntry{Action: "  test  ", Actor: "  admin  ", Target: "  faucet  ", CreatedAt: "2026-11-17T00:00:00Z"}); err != nil {
		t.Fatal(err)
	}
	var action, actor, target string
	if err := s.db.QueryRowContext(context.Background(), "SELECT action, actor, target FROM admin_audit_logs WHERE action = 'test'").Scan(&action, &actor, &target); err != nil {
		t.Fatal(err)
	}
	if action != "test" || actor != "admin" || target != "faucet" {
		t.Fatalf("uncanonical audit: %q %q %q", action, actor, target)
	}
}
