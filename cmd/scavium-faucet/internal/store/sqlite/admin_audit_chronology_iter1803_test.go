package sqlite

import (
	"context"
	"testing"
)

// Audit pagination must select the actual latest records even when distinct
// nanosecond timestamps collapse to the same julianday millisecond.
func TestAdminAudit1803NanosecondRecentWindow(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, row := range []struct{ action, stamp string }{
		{"z_early", "2026-11-22T10:00:00.000000001Z"},
		{"a_middle", "2026-11-22T11:00:00.000000002+01:00"},
		{"b_latest", "2026-11-22T10:00:00.000000003Z"},
	} {
		if _, err := s.db.ExecContext(ctx, `INSERT INTO admin_audit_logs (action, actor, target, detail, created_at) VALUES (?, 'admin', '', '', ?)`, row.action, row.stamp); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.ListAdminAudit(ctx, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Action != "a_middle" || got[1].Action != "b_latest" {
		t.Fatalf("recent window lost nanosecond chronology: %+v", got)
	}
}
