package sqlite

import (
	"context"
	"errors"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/abuse"
)

func TestBlocklist5896KeyedRemovalDetectsLegacyAliasReintroduced(t *testing.T) {
	ctx := context.Background()
	s := openTempStore(t)
	defer s.Close()
	const key = "blocklist5896"
	const addr = "2001:db8::16"
	if err := s.AdminBlocklistWithAuditKey(ctx, false, abuse.KeyTypeIP, addr, "", "operator", key); err != nil {
		t.Fatal(err)
	}
	// A legacy writer/import reintroduces the same block under another spelling.
	if _, err := s.db.ExecContext(ctx, `INSERT INTO admin_blocklist(key_type,key_value,reason,blocked_at) VALUES('ip','2001:0db8:0:0:0:0:0:0016','legacy','2026-12-01T10:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	if err := s.AdminBlocklistWithAuditKey(ctx, false, abuse.KeyTypeIP, addr, "", "operator", key); !errors.Is(err, ErrBlocklistReplayStateConflict) {
		t.Fatalf("keyed removal replay accepted re-blocked IP: %v", err)
	}
	if err := s.AdminBlocklistWithAuditKey(ctx, false, abuse.KeyTypeIP, addr, "", "operator", "blocklist5896-new"); err != nil {
		t.Fatal(err)
	}
	blocked, _, err := s.IsBlocked(ctx, abuse.KeyTypeIP, addr)
	if err != nil || blocked {
		t.Fatalf("new keyed removal failed: blocked=%v err=%v", blocked, err)
	}
	if err := s.AdminBlocklistWithAuditKey(ctx, false, abuse.KeyTypeIP, addr, "", "operator", key); err != nil {
		t.Fatalf("original successful removal should replay after repair: %v", err)
	}
}

func TestBlocklist5897AuditedLegacyRemovalPreservesAudit(t *testing.T) {
	ctx := context.Background()
	s := openTempStore(t)
	defer s.Close()
	if _, err := s.db.ExecContext(ctx, `INSERT INTO admin_blocklist(key_type,key_value,reason,blocked_at) VALUES('ip','::ffff:192.0.2.18','legacy','2026-12-01T10:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	if err := s.AdminBlocklistRemoveWithAudit(ctx, abuse.KeyTypeIP, "192.0.2.18", "operator"); err != nil {
		t.Fatal(err)
	}
	blocked, _, err := s.IsBlocked(ctx, abuse.KeyTypeIP, "::ffff:192.0.2.18")
	if err != nil || blocked {
		t.Fatalf("audited removal left legacy IP blocked: blocked=%v err=%v", blocked, err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='blocklist_remove' AND actor='operator'`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("audited removal count=%d err=%v", count, err)
	}
}
