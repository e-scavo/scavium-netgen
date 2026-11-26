package sqlite

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
)

func TestFailIdentity2882TriggerRollback(t *testing.T) {
	for _, tc := range []struct{ name, update string }{
		{"recipient", "address='0x0000000000000000000000000000000000000001'"},
		{"amount", "amount_wei='999'"},
		{"token", "token_id='forged'"},
		{"created", "created_at='2000-01-01T00:00:00Z'"},
		{"decimals", "token_decimals=9"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			if _, err := s.CreateClaim(ctx, testClaim("fail2882")); err != nil {
				t.Fatal(err)
			}
			if _, err := s.DequeueBatch(ctx, 1); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER fail2882 AFTER UPDATE OF status ON requests WHEN OLD.status='sending' AND NEW.status='queued' BEGIN UPDATE requests SET `+tc.update+` WHERE id=NEW.id; END`); err != nil {
				t.Fatal(err)
			}
			if err := s.Fail(ctx, "fail2882", "retry", 3); err == nil {
				t.Fatal("accepted identity mutation")
			}
			claim, err := s.GetClaim(ctx, "fail2882")
			if err != nil {
				t.Fatal(err)
			}
			if claim.Status != domain.ClaimStatusSending || claim.RetryCount != 0 {
				t.Fatalf("rollback lost: status=%s retries=%d", claim.Status, claim.RetryCount)
			}
		})
	}
}

func TestFailIdentity2883ValidRetryAndTerminal(t *testing.T) {
	for _, max := range []int{1, 3} {
		s := openTempStore(t)
		ctx := context.Background()
		if _, err := s.CreateClaim(ctx, testClaim("fail2883")); err != nil {
			t.Fatal(err)
		}
		if _, err := s.DequeueBatch(ctx, 1); err != nil {
			t.Fatal(err)
		}
		if err := s.Fail(ctx, "fail2883", "valid", max); err != nil {
			t.Fatal(err)
		}
		claim, err := s.GetClaim(ctx, "fail2883")
		if err != nil {
			t.Fatal(err)
		}
		expected := domain.ClaimStatusQueued
		if max == 1 {
			expected = domain.ClaimStatusFailed
		}
		if claim.Status != expected || claim.RetryCount != 1 {
			t.Fatalf("status=%s retries=%d", claim.Status, claim.RetryCount)
		}
		s.Close()
	}
}
