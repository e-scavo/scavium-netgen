package sqlite

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
)

func TestReleaseIdentity2880TriggerRollback(t *testing.T) {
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
			if _, err := s.CreateClaim(ctx, testClaim("release2880")); err != nil {
				t.Fatal(err)
			}
			if _, err := s.DequeueBatch(ctx, 1); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER release2880 AFTER UPDATE OF status ON requests WHEN OLD.status='sending' AND NEW.status='queued' BEGIN UPDATE requests SET `+tc.update+` WHERE id=NEW.id; END`); err != nil {
				t.Fatal(err)
			}
			if err := s.ReleaseUnsentClaim(ctx, "release2880"); err == nil {
				t.Fatal("accepted identity mutation")
			}
			claim, err := s.GetClaim(ctx, "release2880")
			if err != nil {
				t.Fatal(err)
			}
			if claim.Status != domain.ClaimStatusSending {
				t.Fatalf("rollback lost: %s", claim.Status)
			}
		})
	}
}

func TestReleaseIdentity2881Valid(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	if _, err := s.CreateClaim(ctx, testClaim("release2881")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DequeueBatch(ctx, 1); err != nil {
		t.Fatal(err)
	}
	if err := s.ReleaseUnsentClaim(ctx, "release2881"); err != nil {
		t.Fatal(err)
	}
}
