package sqlite

import (
	"context"
	"testing"
)

func TestBlocklist1842RejectsZeroTimestampWithoutPartialInventory(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, v := range []struct{ key, at string }{{"203.0.113.40", "2026-11-22T10:00:00Z"}, {"203.0.113.41", "0001-01-01T00:00:00Z"}} {
		if _, err := s.db.ExecContext(ctx, `INSERT INTO admin_blocklist(key_type,key_value,reason,blocked_at) VALUES ('ip',?,'test',?)`, v.key, v.at); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.ListAdminBlocklist(ctx)
	if err == nil || len(got) != 0 {
		t.Fatalf("expected fail-closed blocklist, got %+v err %v", got, err)
	}
}

func TestCampaign1843RejectsCorruptLifecycleWithoutPartialPage(t *testing.T) {
	for _, tc := range []struct {
		name, created, updated string
		enabled                int
	}{
		{"nonboolean", "2026-11-22T10:00:00Z", "2026-11-22T10:00:01Z", 2},
		{"inverted", "2026-11-22T10:00:00.000000002Z", "2026-11-22T10:00:00.000000001Z", 1},
		{"zero", "0001-01-01T00:00:00Z", "2026-11-22T10:00:01Z", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			if _, err := s.db.ExecContext(ctx, `INSERT INTO campaigns(id,name,token_id,scope,budget_wei,enabled,owner_address,created_at,updated_at) VALUES ('bad1843','bad','token1843','public','1',?,'',?,?)`, tc.enabled, tc.created, tc.updated); err != nil {
				t.Fatal(err)
			}
			got, err := s.ListCampaigns(ctx, 10, 0)
			if err == nil || len(got) != 0 {
				t.Fatalf("expected invalid campaign to reject page; got %+v err %v", got, err)
			}
		})
	}
}
