package sqlite

import (
	"context"
	"database/sql"
	"strings"
	"testing"
	"time"
)

func TestFence916CanonicalExpiryParser(t *testing.T) {
	canonical := "2026-11-17T10:11:12.123456789Z"
	if _, err := parseStoredFenceExpiry916(canonical); err != nil {
		t.Fatal(err)
	}
	for _, raw := range []string{
		"2026-11-17T10:11:12+00:00", "2026-11-17T11:11:12+01:00",
		"2026-11-17T10:11:12.000Z", "2026-11-17t10:11:12Z",
		"2026-11-17T10:11:12Z ", "not-a-date", "",
	} {
		if _, err := parseStoredFenceExpiry916(raw); err == nil {
			t.Errorf("accepted noncanonical expiry %q", raw)
		}
	}
}

func TestFence916CorruptExpiryNeverAuthorizesOperations(t *testing.T) {
	for _, raw := range []string{"2026-11-17T10:11:12+00:00", "2026-11-17T11:11:12+01:00", "2026-11-17T10:11:12.000Z", "bad-date"} {
		t.Run(strings.ReplaceAll(raw, ":", "-"), func(t *testing.T) {
			ctx := context.Background()
			s := openTempStore(t)
			defer s.Close()
			token, err := s.AcquireReconciliationFence(ctx, "expiry-916", time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, raw); err != nil {
				t.Fatal(err)
			}
			before := fence914Snapshot(t, s)
			if _, err := s.AcquireReconciliationFence(ctx, "other-916", time.Second); err == nil {
				t.Fatal("acquired corrupt expiry")
			}
			if _, err := s.RenewReconciliationFence(ctx, *token, time.Minute); err == nil {
				t.Fatal("renewed corrupt expiry")
			}
			if err := s.ReleaseReconciliationFence(ctx, *token); err == nil {
				t.Fatal("released corrupt expiry")
			}
			tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
			if err != nil {
				t.Fatal(err)
			}
			check := ValidateReconciliationFenceTx(ctx, tx, *token)
			_ = tx.Rollback()
			if check == nil {
				t.Fatal("validated corrupt expiry")
			}
			if err := s.validateReconciliationFenceRead321(ctx, *token); err == nil {
				t.Fatal("read validated corrupt expiry")
			}
			if got := fence914Snapshot(t, s); got != before {
				t.Fatalf("corrupt fence mutated: before=%+v after=%+v", before, got)
			}
		})
	}
}

func TestFence916CanonicalLeaseStillRenewsAndTransfers(t *testing.T) {
	ctx := context.Background()
	s := openTempStore(t)
	defer s.Close()
	first, err := s.AcquireReconciliationFence(ctx, "first-916", time.Second*3)
	if err != nil {
		t.Fatal(err)
	}
	renewed, err := s.RenewReconciliationFence(ctx, *first, time.Second*5)
	if err != nil {
		t.Fatal(err)
	}
	if renewed.Generation != first.Generation || !renewed.ExpiresAt.After(first.ExpiresAt) {
		t.Fatal("renewal violated lease contract")
	}
	if err := s.validateReconciliationFenceRead321(ctx, *first); err != nil {
		t.Fatal(err)
	}
	if err := s.ReleaseReconciliationFence(ctx, *first); err != nil {
		t.Fatal(err)
	}
	second, err := s.AcquireReconciliationFence(ctx, "second-916", time.Second*3)
	if err != nil {
		t.Fatal(err)
	}
	if second.Generation <= first.Generation {
		t.Fatal("generation not advanced")
	}
	if err := s.ReleaseReconciliationFence(ctx, *first); err == nil {
		t.Fatal("stale owner released successor")
	}
	if err := s.ReleaseReconciliationFence(ctx, *second); err != nil {
		t.Fatal(err)
	}
}
