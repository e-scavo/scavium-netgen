package sqlite

import (
	"context"
	"testing"
)

// A textual ORDER BY blocked_at incorrectly ranks different RFC3339 offsets
// and can invert two entries separated by one nanosecond.
func TestAdminBlocklist1819ChronologyAcrossOffsetsAndSecondBoundary(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	entries := []struct{ key, at string }{
		{"203.0.113.1", "2026-11-22T10:00:00.999999999Z"},
		{"203.0.113.2", "2026-11-22T11:00:01.000000001+01:00"},
		{"203.0.113.3", "2026-11-22T05:00:01.000000002-05:00"},
	}
	for _, e := range entries {
		if _, err := s.db.ExecContext(ctx, `INSERT INTO admin_blocklist(key_type,key_value,reason,blocked_at) VALUES('ip',?, 'test', ?)`, e.key, e.at); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.ListAdminBlocklist(ctx)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"203.0.113.3", "203.0.113.2", "203.0.113.1"}
	if len(got) != len(want) {
		t.Fatalf("got %d entries", len(got))
	}
	for i, key := range want {
		if got[i].Key != key {
			t.Fatalf("position %d: got %q want %q", i, got[i].Key, key)
		}
	}
}
