package sqlite

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
)

// Recovery inventory must preserve submillisecond order even with timezone offsets.
func TestStrandedRecovery1807NanosecondChronology(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, tc := range []struct{ id, stamp string }{
		{"recovery1807_z", "2026-11-22T10:00:00.000000003Z"},
		{"recovery1807_a", "2026-11-22T10:00:00.000000001Z"},
		{"recovery1807_b", "2026-11-22T11:00:00.000000002+01:00"},
	} {
		c := testClaim(tc.id)
		c.Status = domain.ClaimStatusSending
		if _, err := s.CreateClaim(ctx, c); err != nil {
			t.Fatal(err)
		}
		if _, err := s.db.ExecContext(ctx, `UPDATE requests SET updated_at=? WHERE id=?`, tc.stamp, tc.id); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.ListStrandedSendingReservations(ctx)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"recovery1807_a", "recovery1807_b", "recovery1807_z"}
	if len(got) != len(want) {
		t.Fatalf("count %d", len(got))
	}
	for i, id := range want {
		if got[i].ClaimID != id {
			t.Fatalf("index %d got %s want %s", i, got[i].ClaimID, id)
		}
	}
}
