package sqlite

import (
	"context"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestAdminAudit857RejectsInvalidTimestampWithoutWrite(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, stamp := range []string{"", " ", "not-a-date", "2026-99-17T00:00:00Z", "2026-11-17"} {
		err := s.AppendAdminAudit(ctx, domain.AdminAuditEntry{
			Action: "test", Actor: "admin", CreatedAt: stamp,
		})
		if err == nil {
			t.Fatalf("accepted invalid timestamp %q", stamp)
		}
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("invalid audit entries persisted: %d", count)
	}
}

func TestAdminAudit857CanonicalUTCAndLegacyOffsetOrdering(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	// Insert legacy rows with noncanonical offsets directly to verify that
	// list ordering remains chronological across historical representations.
	for _, row := range []struct{ action, stamp string }{
		{"early", "2026-11-17T09:30:00Z"},
		{"late", "2026-11-17T12:00:00+01:00"},
		{"middle", "2026-11-17T11:00:00+02:00"},
	} {
		if _, err := s.db.ExecContext(ctx, `INSERT INTO admin_audit_logs (action, actor, target, detail, created_at) VALUES (?, 'admin', '', '', ?)`, row.action, row.stamp); err != nil {
			t.Fatal(err)
		}
	}
	// Middle is 09:00 UTC, early 09:30 UTC, late 11:00 UTC.
	entries, err := s.ListAdminAudit(ctx, 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 3 || entries[0].Action != "middle" || entries[1].Action != "early" || entries[2].Action != "late" {
		t.Fatalf("nonchronological historical audit entries: %+v", entries)
	}
	if err := s.AppendAdminAudit(ctx, domain.AdminAuditEntry{
		Action: "new", Actor: "admin", CreatedAt: "2026-11-17T14:00:00+02:00",
	}); err != nil {
		t.Fatal(err)
	}
	entries, err = s.ListAdminAudit(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	expected := time.Date(2026, 11, 17, 12, 0, 0, 0, time.UTC).Format(time.RFC3339Nano)
	if len(entries) != 1 || entries[0].Action != "new" || entries[0].CreatedAt != expected {
		t.Fatalf("UTC normalization or recent audit ordering failed: %+v", entries)
	}
}
