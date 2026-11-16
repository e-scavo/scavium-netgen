package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"
)

// Iter787: malformed operator invocations must not panic, acquire or mutate
// a reconciliation lease. Cancellation must propagate before database access.
func TestReconciliationFenceMissingDependencies787(t *testing.T) {
	var absent *Store
	stores := []*Store{nil, absent, {}}
	token := ReconciliationFence{Generation: 1, Owner: "operator-787"}
	for _, s := range stores {
		if _, err := s.AcquireReconciliationFence(context.Background(), "operator-787", time.Second); err == nil {
			t.Fatal("acquire accepted absent store")
		}
		if _, err := s.RenewReconciliationFence(context.Background(), token, time.Second); err == nil {
			t.Fatal("renew accepted absent store")
		}
		if err := s.ReleaseReconciliationFence(context.Background(), token); err == nil {
			t.Fatal("release accepted absent store")
		}
	}
	s := openTempStore(t)
	defer s.Close()
	if _, err := s.AcquireReconciliationFence(nil, "operator-787", time.Second); err == nil {
		t.Fatal("acquire accepted nil context")
	}
	if _, err := s.RenewReconciliationFence(nil, token, time.Second); err == nil {
		t.Fatal("renew accepted nil context")
	}
	if err := s.ReleaseReconciliationFence(nil, token); err == nil {
		t.Fatal("release accepted nil context")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := s.AcquireReconciliationFence(ctx, "operator-787", time.Second); !errors.Is(err, context.Canceled) {
		t.Fatalf("acquire cancellation: %v", err)
	}
	if _, err := s.RenewReconciliationFence(ctx, token, time.Second); !errors.Is(err, context.Canceled) {
		t.Fatalf("renew cancellation: %v", err)
	}
	if err := s.ReleaseReconciliationFence(ctx, token); !errors.Is(err, context.Canceled) {
		t.Fatalf("release cancellation: %v", err)
	}
	acquired, err := s.AcquireReconciliationFence(context.Background(), "operator-787", time.Minute)
	if err != nil {
		t.Fatalf("cancelled acquisition changed lease: %v", err)
	}
	if err := s.ReleaseReconciliationFence(context.Background(), *acquired); err != nil {
		t.Fatal(err)
	}
}

func TestReconciliationFenceTxInvalidContextAndOwner787(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	tx, err := s.db.BeginTx(context.Background(), &sql.TxOptions{ReadOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	for _, tc := range []struct {
		ctx   context.Context
		owner string
	}{
		{nil, "operator-787"},
		{context.Background(), " operator-787"},
		{context.Background(), "operator-787 "},
	} {
		if err := ValidateReconciliationFenceTx(tc.ctx, tx, ReconciliationFence{Generation: 1, Owner: tc.owner}); err == nil {
			t.Fatal("accepted malformed validation input")
		}
	}
}
