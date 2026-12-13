package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// All three entry points must agree on what constitutes durable authority.
// A malformed, expired-looking record cannot be interpreted as an unlocked
// payout gate merely because SQLite's julianday can parse or ignore it.
func TestReservation917CorruptFenceBlocksBothReservationPaths(t *testing.T) {
	cases := []struct{ name, update string }{
		{"noncanonical-offset", `UPDATE reconciliation_fence SET expires_at='1970-01-01T00:00:00+00:00' WHERE id=1`},
		{"noncanonical-fraction", `UPDATE reconciliation_fence SET expires_at='1970-01-01T00:00:00.000Z' WHERE id=1`},
		{"noncanonical-zone", `UPDATE reconciliation_fence SET expires_at='1970-01-01T01:00:00+01:00' WHERE id=1`},
		{"invalid-expiry", `UPDATE reconciliation_fence SET expires_at='not-a-time' WHERE id=1`},
		{"unicode-space", `UPDATE reconciliation_fence SET generation=2,owner='a b',expires_at='1970-01-01T00:00:00Z' WHERE id=1`},
		{"unicode-format", "UPDATE reconciliation_fence SET generation=2,owner='a\u200bb',expires_at='1970-01-01T00:00:00Z' WHERE id=1"},
		{"zero-generation-owner", `UPDATE reconciliation_fence SET generation=0,owner='operator',expires_at='1970-01-01T00:00:00Z' WHERE id=1`},
		{"invalid-owner-blob", `UPDATE reconciliation_fence SET generation=2,owner=x'ff',expires_at='1970-01-01T00:00:00Z' WHERE id=1`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			if _, err := s.db.ExecContext(ctx, tc.update); err != nil {
				t.Fatal(err)
			}
			before := fence914Snapshot(t, s)
			tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
			if err != nil {
				t.Fatal(err)
			}
			gateErr := rejectLiveReconciliationFence356(ctx, tx)
			_ = tx.Rollback()
			if gateErr == nil {
				t.Fatal("read gate accepted corrupt fence")
			}
			if _, err := s.DequeueOneForPayout(ctx); err == nil {
				t.Fatal("exclusive reservation accepted corrupt fence")
			}
			if _, err := s.DequeueBatch(ctx, 1); err == nil {
				t.Fatal("batch reservation accepted corrupt fence")
			}
			if got := fence914Snapshot(t, s); got != before {
				t.Fatalf("gate mutated corrupt authority: before=%+v after=%+v", before, got)
			}
		})
	}
}

func TestReservation917LiveAndReleasedFenceBoundary(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	lease, err := s.AcquireReconciliationFence(ctx, "operator-917", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	blocked := rejectLiveReconciliationFence356(ctx, tx)
	_ = tx.Rollback()
	if !errors.Is(blocked, domain.ErrReconciliationFenceActive) {
		t.Fatalf("live lease not protected: %v", blocked)
	}
	if err := s.ReleaseReconciliationFence(ctx, *lease); err != nil {
		t.Fatal(err)
	}
	tx, err = s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	allowed := rejectLiveReconciliationFence356(ctx, tx)
	_ = tx.Rollback()
	if allowed != nil {
		t.Fatalf("released lease blocked: %v", allowed)
	}
}

func TestReservation917ExpiredWellFormedOwnerAllowsGate(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_fence SET generation=3,owner='expired-917',expires_at='2000-01-01T00:00:00Z' WHERE id=1`); err != nil {
		t.Fatal(err)
	}
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	gateErr := rejectLiveReconciliationFence356(ctx, tx)
	_ = tx.Rollback()
	if gateErr != nil {
		t.Fatalf("valid expired lease blocked reservation: %v", gateErr)
	}
}

// A generation-zero record with an owner cannot be an issued lease: the
// initial empty row is generation zero and acquisition starts at generation 1.
// Both acquisition and payout reservation must reject the same corruption.
func TestReservation917ZeroGenerationCannotBecomeOwner(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_fence SET generation=0,owner='expired-owner',expires_at='1970-01-01T00:00:00Z' WHERE id=1`); err != nil {
		t.Fatal(err)
	}
	before := fence914Snapshot(t, s)
	if tok, err := s.AcquireReconciliationFence(ctx, "new-owner", time.Minute); err == nil || tok != nil {
		t.Fatalf("corrupt generation zero acquired: %v %v", tok, err)
	}
	if after := fence914Snapshot(t, s); after != before {
		t.Fatalf("corruption silently rewritten: %+v %+v", before, after)
	}
}
