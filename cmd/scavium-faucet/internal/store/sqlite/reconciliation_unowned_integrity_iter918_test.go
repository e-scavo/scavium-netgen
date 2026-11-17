package sqlite

import (
	"context"
	"database/sql"
	"testing"
	"time"
)

// An unowned row is either the migration sentinel or a released lease.
// Both write the same sentinel. An arbitrary expired timestamp is corruption.
func TestUnowned918CorruptExpiredTimestampBlocksEveryReservation(t *testing.T) {
	for _, tc := range []struct{ name, expiry string }{
		{"year-1969", "1969-12-31T23:59:59Z"},
		{"year-2000", "2000-01-01T00:00:00Z"},
		{"future", "2999-01-01T00:00:00Z"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_fence SET owner='',expires_at=? WHERE id=1`, tc.expiry); err != nil {
				t.Fatal(err)
			}
			before := fence914Snapshot(t, s)
			if tok, err := s.AcquireReconciliationFence(ctx, "new-918", time.Minute); err == nil || tok != nil {
				t.Fatalf("corrupt unowned row acquired: %v %v", tok, err)
			}
			tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
			if err != nil {
				t.Fatal(err)
			}
			gateErr := rejectLiveReconciliationFence356(ctx, tx)
			_ = tx.Rollback()
			if gateErr == nil {
				t.Fatal("corrupt unowned row passed reservation gate")
			}
			if _, err := s.DequeueOneForPayout(ctx); err == nil {
				t.Fatal("exclusive payout accepted corrupt unowned row")
			}
			if _, err := s.DequeueBatch(ctx, 1); err == nil {
				t.Fatal("batch payout accepted corrupt unowned row")
			}
			if after := fence914Snapshot(t, s); after != before {
				t.Fatalf("corruption mutated: before=%+v after=%+v", before, after)
			}
		})
	}
}

func TestUnowned918ReleasedAndExpiredOwnedRemainValid(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, owner := range []string{"first-918", "second-918"} {
		tok, err := s.AcquireReconciliationFence(ctx, owner, time.Minute)
		if err != nil {
			t.Fatal(err)
		}
		if err := s.ReleaseReconciliationFence(ctx, *tok); err != nil {
			t.Fatal(err)
		}
		tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
		if err != nil {
			t.Fatal(err)
		}
		gateErr := rejectLiveReconciliationFence356(ctx, tx)
		_ = tx.Rollback()
		if gateErr != nil {
			t.Fatalf("released gate blocked: %v", gateErr)
		}
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_fence SET owner='expired-918',expires_at='1970-01-01T00:00:00Z' WHERE id=1`); err != nil {
		t.Fatal(err)
	}
	tok, err := s.AcquireReconciliationFence(ctx, "takeover-918", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.ReleaseReconciliationFence(ctx, *tok); err != nil {
		t.Fatal(err)
	}
}

func TestUnowned918CorruptionBlocksSignedCanonicalRecovery(t *testing.T) {
	path, claim, hash := recovery913Fixture(t)
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_fence SET owner='',expires_at='2000-01-01T00:00:00Z' WHERE id=1`); err != nil {
		t.Fatal(err)
	}
	rpc := recovery913Canonical(hash)
	if err := recovery913Run(t, s, rpc, "recovery-918-corrupt"); err == nil {
		t.Fatal("recovered under corrupt unowned fence")
	}
	recovery913Counts(t, s, claim, 0, 1)
	if rpc.sends != 0 {
		t.Fatal("unexpected rebroadcast")
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at='1970-01-01T00:00:00Z' WHERE id=1`); err != nil {
		t.Fatal(err)
	}
	rpc = recovery913Canonical(hash)
	if err := recovery913Run(t, s, rpc, "recovery-918-repaired"); err != nil {
		t.Fatal(err)
	}
	recovery913Counts(t, s, claim, 1, 0)
	if rpc.sends != 0 {
		t.Fatal("recovery rebroadcast")
	}
}
