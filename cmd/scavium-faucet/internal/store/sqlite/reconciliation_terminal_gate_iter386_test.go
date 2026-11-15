package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestUnsentTransitionsRespectReconciliationFence386(t *testing.T) {
	for _, tc := range []struct {
		name   string
		action func(*Store, context.Context, string) error
	}{
		{"release", func(s *Store, ctx context.Context, id string) error { return s.ReleaseUnsentClaim(ctx, id) }},
		{"fail", func(s *Store, ctx context.Context, id string) error { return s.Fail(ctx, id, "definitive failure", 3) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			s := openTempStore(t)
			defer s.Close()
			c := testClaim("unsent_gate_386")
			c.Status = domain.ClaimStatusSending
			if _, err := s.CreateClaim(ctx, c); err != nil {
				t.Fatal(err)
			}
			lease, err := s.AcquireReconciliationFence(ctx, "operator-386", time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			if err := tc.action(s, ctx, c.ID); !errors.Is(err, domain.ErrReconciliationFenceActive) {
				t.Fatalf("expected active lease: %v", err)
			}
			got, err := s.GetClaim(ctx, c.ID)
			if err != nil {
				t.Fatal(err)
			}
			if got.Status != domain.ClaimStatusSending || got.RetryCount != 0 {
				t.Fatalf("changed under lease: %+v", got)
			}
			if err := s.ReleaseReconciliationFence(ctx, *lease); err != nil {
				t.Fatal(err)
			}
			if err := tc.action(s, ctx, c.ID); err != nil {
				t.Fatalf("not resumed: %v", err)
			}
			got, err = s.GetClaim(ctx, c.ID)
			if err != nil {
				t.Fatal(err)
			}
			if got.Status != domain.ClaimStatusQueued {
				t.Fatalf("not queued: %+v", got)
			}
		})
	}
}

func TestUnsentTransitionsRejectCorruptFence387(t *testing.T) {
	for _, action := range []func(*Store, context.Context, string) error{
		func(s *Store, ctx context.Context, id string) error { return s.ReleaseUnsentClaim(ctx, id) },
		func(s *Store, ctx context.Context, id string) error { return s.Fail(ctx, id, "error", 3) },
	} {
		ctx := context.Background()
		s := openTempStore(t)
		c := testClaim("corrupt_unsent_387")
		c.Status = domain.ClaimStatusSending
		if _, err := s.CreateClaim(ctx, c); err != nil {
			t.Fatal(err)
		}
		if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at='invalid' WHERE id=1`); err != nil {
			t.Fatal(err)
		}
		if err := action(s, ctx, c.ID); err == nil {
			t.Fatal("corrupt fence permitted mutation")
		}
		got, err := s.GetClaim(ctx, c.ID)
		if err != nil {
			t.Fatal(err)
		}
		if got.Status != domain.ClaimStatusSending || got.RetryCount != 0 {
			t.Fatalf("corrupt fence changed claim: %+v", got)
		}
		s.Close()
	}
}
