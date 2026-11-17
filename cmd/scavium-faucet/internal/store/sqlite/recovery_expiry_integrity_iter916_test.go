package sqlite

import (
	"context"
	"testing"
	"time"
)

// A canonical receipt is not authority to bypass a malformed persistent
// reconciliation fence, even if its timestamp represents an expired lease.
func TestRecovery916NoncanonicalFenceBlocksCanonicalPayout(t *testing.T) {
	path, claim, hash := recovery913Fixture(t)
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	for _, expiry := range []string{"1970-01-01T00:00:00+00:00", "1970-01-01T00:00:00.000Z"} {
		if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_fence SET owner='',expires_at=? WHERE id=1`, expiry); err != nil {
			t.Fatal(err)
		}
		rpc := recovery913Canonical(hash)
		if err := recovery913Run(t, s, rpc, "recovery-916"); err == nil {
			t.Fatalf("preflight accepted corrupt expiry %q", expiry)
		}
		recovery913Counts(t, s, claim, 0, 1)
		if rpc.sends != 0 {
			t.Fatalf("unsafe RPC send for %q", expiry)
		}
	}
	// Operator repair is explicit; recovery must not silently rewrite corruption.
	if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_fence SET owner='',expires_at=? WHERE id=1`, time.Unix(0, 0).UTC().Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	rpc := recovery913Canonical(hash)
	if err := recovery913Run(t, s, rpc, "recovery-916-repaired"); err != nil {
		t.Fatal(err)
	}
	recovery913Counts(t, s, claim, 1, 0)
	if rpc.sends != 0 {
		t.Fatal("recovery broadcast a payout")
	}
}
