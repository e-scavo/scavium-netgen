package sqlite

import (
	"context"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2877-2878: an AFTER trigger may undo the release or inject payout
// evidence while SQLite still reports one updated row. Never commit that
// ambiguous outcome, and preserve the original sending reservation.
func TestReleasePostcondition2877(t *testing.T) {
	cases := []struct{ name, action string }{
		{"restore-sending", "UPDATE requests SET status='sending' WHERE id=NEW.id"},
		{"tamper-chronology", "UPDATE requests SET updated_at='2000-01-01T00:00:00Z' WHERE id=NEW.id"},
		{"delete-claim", "DELETE FROM requests WHERE id=NEW.id"},
		{"tamper-reason", "UPDATE requests SET reason='forged' WHERE id=NEW.id"},
		{"tamper-retries", "UPDATE requests SET retry_count=42 WHERE id=NEW.id"},
		{"tamper-deadline", "UPDATE requests SET next_attempt_at='2026-01-01T00:00:00Z' WHERE id=NEW.id"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			if _, err := s.CreateClaim(ctx, testClaim("release2877")); err != nil {
				t.Fatal(err)
			}
			if _, err := s.DequeueBatch(ctx, 1); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER release2877 AFTER UPDATE OF status ON requests WHEN OLD.status='sending' AND NEW.status='queued' BEGIN `+tc.action+`; END`); err != nil {
				t.Fatal(err)
			}
			if err := s.ReleaseUnsentClaim(ctx, "release2877"); err == nil {
				t.Fatal("accepted corrupted release")
			}
			got, err := s.GetClaim(ctx, "release2877")
			if err != nil {
				t.Fatal(err)
			}
			if got.Status != domain.ClaimStatusSending {
				t.Fatalf("rollback failed: %s", got.Status)
			}
		})
	}
}

func TestReleasePostcondition2878Valid(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	if _, err := s.CreateClaim(ctx, testClaim("release2878")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DequeueBatch(ctx, 1); err != nil {
		t.Fatal(err)
	}
	if err := s.ReleaseUnsentClaim(ctx, "release2878"); err != nil {
		t.Fatal(err)
	}
	got, err := s.GetClaim(ctx, "release2878")
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != domain.ClaimStatusQueued {
		t.Fatalf("valid release failed: %s", got.Status)
	}
}
