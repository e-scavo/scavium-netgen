package sqlite

import (
	"context"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestChronology860StrandedSendingUsesInstantOrder(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, id := range []string{"late860", "early860"} {
		c := testClaim(id)
		c.Status = domain.ClaimStatusSending
		if _, err := s.CreateClaim(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	for id, stamp := range map[string]string{
		"early860": "2026-01-01T13:00:00+03:00",
		"late860":  "2026-01-01T11:00:00Z",
	} {
		if _, err := s.db.ExecContext(ctx, `UPDATE requests SET updated_at=? WHERE id=?`, stamp, id); err != nil {
			t.Fatal(err)
		}
	}
	items, err := s.ListStrandedSendingReservations(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 || items[0].ClaimID != "early860" || items[1].ClaimID != "late860" {
		t.Fatalf("incorrect chronological inventory: %+v", items)
	}
}

func TestChronology860ReadBoundaryMatrix(t *testing.T) {
	var nilStore *Store
	uninitialized := &Store{}
	for name, fn := range map[string]func(*Store, context.Context) error{
		"stranded": func(s *Store, ctx context.Context) error {
			_, err := s.ListStrandedSendingReservations(ctx)
			return err
		},
		"signed": func(s *Store, ctx context.Context) error { _, err := s.ListUnresolvedSignedAttempts(ctx); return err },
	} {
		t.Run(name, func(t *testing.T) {
			if err := fn(nilStore, context.Background()); err == nil {
				t.Fatal("nil store accepted")
			}
			if err := fn(uninitialized, context.Background()); err == nil {
				t.Fatal("uninitialized store accepted")
			}
			s := openTempStore(t)
			defer s.Close()
			if err := fn(s, nil); err == nil {
				t.Fatal("nil context accepted")
			}
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			if err := fn(s, ctx); err == nil {
				t.Fatal("cancelled context accepted")
			}
		})
	}
}
