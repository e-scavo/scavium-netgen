package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestFence2244WritePostconditions(t *testing.T) {
	for _, op := range []string{"acquire", "renew", "release"} {
		t.Run(op, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			var token *ReconciliationFence
			var err error
			if op != "acquire" {
				token, err = s.AcquireReconciliationFence(ctx, "worker-2244", time.Minute)
				if err != nil {
					t.Fatal(err)
				}
			}
			before := fence914Snapshot(t, s)
			// AFTER UPDATE changes the actual row without changing the outer UPDATE count.
			if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER fence2244_corrupt AFTER UPDATE ON reconciliation_fence BEGIN UPDATE reconciliation_fence SET owner='unexpected-owner' WHERE id=1; END`); err != nil {
				t.Fatal(err)
			}
			switch op {
			case "acquire":
				_, err = s.AcquireReconciliationFence(ctx, "worker-2244", time.Minute)
			case "renew":
				_, err = s.RenewReconciliationFence(ctx, *token, 2*time.Minute)
			case "release":
				err = s.ReleaseReconciliationFence(ctx, *token)
			}
			if err == nil || !strings.Contains(err.Error(), "postcondition mismatch") {
				t.Fatalf("expected postcondition failure, got %v", err)
			}
			if after := fence914Snapshot(t, s); after != before {
				t.Fatalf("rollback failed: before=%+v after=%+v", before, after)
			}
			if _, err := s.db.ExecContext(ctx, `DROP TRIGGER fence2244_corrupt`); err != nil {
				t.Fatal(err)
			}
			if op == "acquire" {
				token, err = s.AcquireReconciliationFence(ctx, "worker-2244", time.Minute)
				if err != nil {
					t.Fatal(err)
				}
			}
			renewed, err := s.RenewReconciliationFence(ctx, *token, 2*time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			if err := s.ReleaseReconciliationFence(ctx, *renewed); err != nil {
				t.Fatal(err)
			}
			successor, err := s.AcquireReconciliationFence(ctx, "successor-2244", time.Minute)
			if err != nil || successor.Generation != token.Generation+1 {
				t.Fatalf("successor=%+v err=%v", successor, err)
			}
		})
	}
}
