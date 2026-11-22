package sqlite

import (
	"context"
	"testing"
)

// Campaign pagination must preserve nanoseconds across timezone offsets.
func TestCampaign1805NanosecondPagination(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, tc := range []struct{ id, stamp string }{
		{"campaign1805_z_early", "2026-11-22T10:00:00.000000001Z"},
		{"campaign1805_a_middle", "2026-11-22T11:00:00.000000002+01:00"},
		{"campaign1805_b_latest", "2026-11-22T10:00:00.000000003Z"},
	} {
		_, err := s.db.ExecContext(ctx, `INSERT INTO campaigns(id,name,token_id,scope,budget_wei,enabled,owner_address,created_at,updated_at) VALUES (?,?,?,'public','1',0,'',?,?)`, tc.id, tc.id, "token1805", tc.stamp, tc.stamp)
		if err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.ListCampaigns(ctx, 2, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].ID != "campaign1805_b_latest" || got[1].ID != "campaign1805_a_middle" {
		t.Fatalf("wrong campaign pagination: %+v", got)
	}
}
