package sqlite

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"strings"
	"testing"
)

func TestRecovery1675RejectsNoncanonicalReceivedIdentityAtomically(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, id := range []string{"valid1675", "invalid1675"} {
		c := testClaim(id)
		c.Status = domain.ClaimStatusReceived
		if _, err := s.CreateClaim(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET id=? WHERE id=?`, " invalid1675 ", "invalid1675"); err != nil {
		t.Fatal(err)
	}
	n, err := s.RecoverReceivedClaims(ctx, 1)
	if err == nil || !strings.Contains(err.Error(), "identity") || n != 0 {
		t.Fatalf("invalid identity promoted: n=%d err=%v", n, err)
	}
	for _, id := range []string{"valid1675", " invalid1675 "} {
		var status string
		if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
			t.Fatal(err)
		}
		if status != string(domain.ClaimStatusReceived) {
			t.Fatalf("%q became %s", id, status)
		}
	}
}

func TestRecovery1676RejectsBlankReceivedIdentity(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	c := testClaim("blank1676")
	c.Status = domain.ClaimStatusReceived
	if _, err := s.CreateClaim(ctx, c); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET id='' WHERE id=?`, c.ID); err != nil {
		t.Fatal(err)
	}
	n, err := s.RecoverReceivedClaims(ctx, 1)
	if err == nil || !strings.Contains(err.Error(), "identity") || n != 0 {
		t.Fatalf("blank identity accepted: n=%d err=%v", n, err)
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=''`).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != string(domain.ClaimStatusReceived) {
		t.Fatalf("blank identity mutated to %s", status)
	}
}
