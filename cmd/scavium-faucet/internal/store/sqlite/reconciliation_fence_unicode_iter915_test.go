package sqlite

import (
	"context"
	"database/sql"
	"strings"
	"testing"
	"time"
)

// Unicode formatting controls and embedded non-ASCII whitespace are visually
// ambiguous owner identities; they must never acquire or authorize a fence.
func TestFence915UnicodeSpoofingRejectedAcrossAllOperations(t *testing.T) {
	ctx := context.Background()
	s := openTempStore(t)
	defer s.Close()
	bad := []string{
		"operator\u200bblue", // zero-width space
		"operator\u202ered",  // right-to-left override
		"operator\u2066blue", // left-to-right isolate
		"operator\u00a0blue", // nonbreaking space
		"operator\u2003blue", // em space
		"operator\u2028blue", // line separator
		"operator\ufeffblue", // zero-width no-break space
	}
	original := fence914Snapshot(t, s)
	for _, owner := range bad {
		if tok, err := s.AcquireReconciliationFence(ctx, owner, 3*time.Second); err == nil || tok != nil {
			t.Fatalf("owner %q acquired: %v", owner, err)
		}
		if got := fence914Snapshot(t, s); got != original {
			t.Fatalf("invalid owner %q mutated lease: %+v", owner, got)
		}
	}
	live, err := s.AcquireReconciliationFence(ctx, "operator-blue", 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	held := fence914Snapshot(t, s)
	for _, owner := range bad {
		forged := *live
		forged.Owner = owner
		if _, err := s.RenewReconciliationFence(ctx, forged, 5*time.Second); err == nil {
			t.Fatalf("renew accepted %q", owner)
		}
		if err := s.ReleaseReconciliationFence(ctx, forged); err == nil {
			t.Fatalf("release accepted %q", owner)
		}
		tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
		if err != nil {
			t.Fatal(err)
		}
		validation := ValidateReconciliationFenceTx(ctx, tx, forged)
		_ = tx.Rollback()
		if validation == nil {
			t.Fatalf("validation accepted %q", owner)
		}
		if got := fence914Snapshot(t, s); got != held {
			t.Fatalf("spoof %q changed live lease: %+v", owner, got)
		}
	}
	if err := s.ReleaseReconciliationFence(ctx, *live); err != nil {
		t.Fatal(err)
	}
}

// Even an expired, malformed persisted owner is not safe to overwrite. This
// preserves forensic evidence and prevents generation reuse after corruption.
func TestFence915CorruptUnicodeOwnerFailsClosedWithoutMutation(t *testing.T) {
	for _, owner := range []string{"legacy\u200bowner", "legacy\u202eowner", "legacy\u00a0owner"} {
		t.Run(strings.ReplaceAll(owner, "legacy", "case"), func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_fence SET owner=?,expires_at=? WHERE id=1`, owner, time.Now().Add(-time.Hour).UTC().Format(time.RFC3339Nano)); err != nil {
				t.Fatal(err)
			}
			before := fence914Snapshot(t, s)
			if tok, err := s.AcquireReconciliationFence(ctx, "safe-owner", time.Second); err == nil || tok != nil {
				t.Fatalf("corrupt row acquired: %v", err)
			}
			if got := fence914Snapshot(t, s); got != before {
				t.Fatalf("corrupt row overwritten: %+v", got)
			}
		})
	}
}

func TestFence915OrdinaryUnicodeAndASCIIRemainValid(t *testing.T) {
	for _, owner := range []string{"owner-915", "operador_915", "equipo-ñ", "service/region:1"} {
		t.Run(owner, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			tok, err := s.AcquireReconciliationFence(ctx, owner, 3*time.Second)
			if err != nil {
				t.Fatal(err)
			}
			renewed, err := s.RenewReconciliationFence(ctx, *tok, 5*time.Second)
			if err != nil {
				t.Fatal(err)
			}
			if renewed.Generation != tok.Generation {
				t.Fatal("renewal changed generation")
			}
			if err := s.ReleaseReconciliationFence(ctx, *tok); err != nil {
				t.Fatal(err)
			}
		})
	}
}
