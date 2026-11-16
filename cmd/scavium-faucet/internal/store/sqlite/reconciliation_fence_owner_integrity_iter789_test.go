package sqlite

import (
	"context"
	"database/sql"
	"strings"
	"testing"
	"time"
)

// Iter789: operator identities must not contain control characters. All
// lease entry points reject them before touching the database.
func TestReconciliationFenceRejectControlOwners789(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, owner := range []string{"operator\x00id", "operator\nid", "operator\tid", "operator\rid", "operator\u0085id", strings.Repeat("x", 257)} {
		if _, err := s.AcquireReconciliationFence(ctx, owner, time.Minute); err == nil {
			t.Fatalf("acquire accepted owner %q", owner)
		}
		token := ReconciliationFence{Generation: 1, Owner: owner}
		if _, err := s.RenewReconciliationFence(ctx, token, time.Minute); err == nil {
			t.Fatalf("renew accepted owner %q", owner)
		}
		if err := s.ReleaseReconciliationFence(ctx, token); err == nil {
			t.Fatalf("release accepted owner %q", owner)
		}
		if err := s.validateReconciliationFenceRead321(ctx, token); err == nil {
			t.Fatalf("read accepted owner %q", owner)
		}
		tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
		if err != nil {
			t.Fatal(err)
		}
		if err := ValidateReconciliationFenceTx(ctx, tx, token); err == nil {
			t.Fatalf("tx accepted owner %q", owner)
		}
		_ = tx.Rollback()
	}
	good, err := s.AcquireReconciliationFence(ctx, "operator-789", time.Minute)
	if err != nil {
		t.Fatalf("invalid inputs mutated lease: %v", err)
	}
	if err := s.ReleaseReconciliationFence(ctx, *good); err != nil {
		t.Fatal(err)
	}
}

// An expired persisted lease with a corrupt owner must not be silently
// replaced: otherwise corruption is hidden from the operator.
func TestReconciliationFenceCorruptExpiredOwnerFailsClosed789(t *testing.T) {
	for i, owner := range []string{"bad\x00owner", "bad\nowner", "bad\towner", strings.Repeat("z", 257)} {
		// Bounded subtest names: testing.T.TempDir incorporates the name into
		// its filesystem path, and a 257-byte owner exceeds NAME_MAX.
		name := []string{"nul", "newline", "tab", "overlong"}[i]
		t.Run(name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_fence SET owner=?,expires_at='1970-01-01T00:00:00Z' WHERE id=1`, owner); err != nil {
				t.Fatal(err)
			}
			if _, err := s.AcquireReconciliationFence(ctx, "operator-789", time.Minute); err == nil {
				t.Fatal("replaced corrupt expired lease")
			}
			var persisted string
			if err := s.db.QueryRowContext(ctx, `SELECT owner FROM reconciliation_fence WHERE id=1`).Scan(&persisted); err != nil {
				t.Fatal(err)
			}
			if persisted != owner {
				t.Fatalf("corruption was overwritten: %q", persisted)
			}
		})
	}
}
