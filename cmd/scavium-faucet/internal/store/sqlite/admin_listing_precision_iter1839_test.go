package sqlite

import (
	"context"
	"testing"
)

// Iter1839: LIMIT must be applied after nanosecond ordering, not after
// rounded SQLite REAL comparisons with an ID-based tie-breaker.
func TestAdminAudit1839NanosecondBoundedWindow(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, v := range []struct{ action, at string }{
		{"z_old1839", "2026-11-22T11:00:00.123456788+01:00"},
		{"a_new1839", "2026-11-22T10:00:00.123456790Z"},
		{"m_mid1839", "2026-11-22T05:00:00.123456789-05:00"},
	} {
		if _, err := s.db.ExecContext(ctx, `INSERT INTO admin_audit_logs(action,actor,target,detail,created_at) VALUES (?,'admin','','',?)`, v.action, v.at); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.ListAdminAudit(ctx, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Action != "m_mid1839" || got[1].Action != "a_new1839" {
		t.Fatalf("bounded audit ordering: %+v", got)
	}
}

// Iter1840: the unbounded blocklist uses the same fractional comparator;
// offsets and a reversed ID insertion order must not determine chronology.
func TestAdminBlocklist1840AdjacentNanoseconds(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, v := range []struct{ key, at string }{
		{"203.0.113.11", "2026-11-22T10:00:00.123456790Z"},
		{"203.0.113.12", "2026-11-22T11:00:00.123456788+01:00"},
		{"203.0.113.13", "2026-11-22T05:00:00.123456789-05:00"},
	} {
		if _, err := s.db.ExecContext(ctx, `INSERT INTO admin_blocklist(key_type,key_value,reason,blocked_at) VALUES('ip',?,'test',?)`, v.key, v.at); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.ListAdminBlocklist(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 || got[0].Key != "203.0.113.11" || got[1].Key != "203.0.113.13" || got[2].Key != "203.0.113.12" {
		t.Fatalf("blocklist ordering: %+v", got)
	}
}

// Iter1841: do not surface a corrupt selected audit row as valid evidence.
// The failure must be read-only and must not return a partial list.
func TestAdminAudit1841RejectsCorruptSelectedTimestamp(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	if _, err := s.db.ExecContext(ctx, `INSERT INTO admin_audit_logs(action,actor,target,detail,created_at) VALUES ('corrupt1841','admin','','','not-a-timestamp')`); err != nil {
		t.Fatal(err)
	}
	if got, err := s.ListAdminAudit(ctx, 1); err == nil || len(got) != 0 {
		t.Fatalf("expected fail-closed audit listing; got %+v err %v", got, err)
	}
	var stamp string
	if err := s.db.QueryRowContext(ctx, `SELECT created_at FROM admin_audit_logs WHERE action='corrupt1841'`).Scan(&stamp); err != nil {
		t.Fatal(err)
	}
	if stamp != "not-a-timestamp" {
		t.Fatalf("read mutated corrupt evidence: %q", stamp)
	}
}
