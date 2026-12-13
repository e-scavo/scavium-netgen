package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
)

// Iter2225: the optional operator inspection is not an authority handoff.
// A second SQLite connection can replace the lease while the callback runs;
// the original recovery must fail even if the callback itself returns nil.
func TestRecovery2225FinalCallbackCrossHandleLeaseHandoff(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	var path string
	if err := s.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	other, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	rpc := &reconciliationRPC86{chainID: 31337, height: 102, receiptErr: ethereum.NotFound}
	reached := false
	_, err = s.reconcileConfirmedSignedTransactionsRenewingWithCheck423(ctx, rpc, 3, "owner-2225", 3*time.Second, 1, func(context.Context) error {
		reached = true
		// Simulate an external operator changing persistent ownership during the
		// final callback, not through the original store's in-memory token.
		_, e := other.db.ExecContext(ctx, `UPDATE reconciliation_fence SET owner='successor-2225', generation=generation+1 WHERE id=1 AND owner='owner-2225'`)
		return e
	})
	if !reached {
		t.Fatal("final callback not reached")
	}
	if err == nil {
		t.Fatal("stale operator acknowledged success after durable lease handoff")
	}
	if !strings.Contains(err.Error(), "fence") && !strings.Contains(err.Error(), "lease") {
		t.Fatalf("unexpected handoff rejection: %v", err)
	}
}

// Iter2226-2227: owner and generation are independent authority boundaries.
// Both must be validated after a callback, even if its RPC work completed.
func TestRecovery2226And2227FinalCallbackPartialAuthorityReplacement(t *testing.T) {
	for _, tc := range []struct{ name, update string }{
		{"owner-only-2226", `UPDATE reconciliation_fence SET owner='successor-2226' WHERE id=1 AND owner='owner-2226'`},
		{"generation-only-2227", `UPDATE reconciliation_fence SET generation=generation+1 WHERE id=1 AND owner='owner-2226'`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			var path string
			if err := s.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
				t.Fatal(err)
			}
			other, err := Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer other.Close()
			rpc := &reconciliationRPC86{chainID: 31337, height: 102, receiptErr: ethereum.NotFound}
			reached := false
			_, err = s.reconcileConfirmedSignedTransactionsRenewingWithCheck423(ctx, rpc, 3, "owner-2226", 3*time.Second, 1, func(context.Context) error {
				reached = true
				_, e := other.db.ExecContext(ctx, tc.update)
				return e
			})
			if !reached {
				t.Fatal("final callback not reached")
			}
			if err == nil {
				t.Fatal("operator accepted partial replacement of durable authority")
			}
		})
	}
}
