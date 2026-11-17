package sqlite

import (
	"context"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestAdminCancel852CannotBeRetriedThroughCustomReason(t *testing.T) {
	for _, suppliedReason := range []string{"", "manual cancellation", "cancelled by admin", "  cancelled by admin  "} {
		t.Run(suppliedReason, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			// Every subtest owns a distinct request identity. Reusing the same
			// fixed primary key makes a leaked fixture visible only as a
			// sporadic UNIQUE constraint failure in a later suite run.
			claim := testClaim("cancel-reason-852-" + t.Name())
			var existing int
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM requests WHERE id = ?`, claim.ID).Scan(&existing); err != nil {
				t.Fatalf("inspect fresh fixture: %v", err)
			}
			if existing != 0 {
				t.Fatalf("test fixture already contains request %q", claim.ID)
			}
			claim.Status = domain.ClaimStatusQueued
			if _, err := s.CreateClaim(ctx, claim); err != nil {
				t.Fatal(err)
			}
			changed, err := s.AdminCancelClaim(ctx, claim.ID, suppliedReason)
			if err != nil || !changed {
				t.Fatalf("cancel changed=%v err=%v", changed, err)
			}
			got, err := s.GetClaim(ctx, claim.ID)
			if err != nil {
				t.Fatal(err)
			}
			if got.Status != domain.ClaimStatusRejected || got.Reason != "cancelled by admin" {
				t.Fatalf("unexpected cancellation state: %s %q", got.Status, got.Reason)
			}
			changed, err = s.AdminRetryClaim(ctx, claim.ID)
			if err != nil || changed {
				t.Fatalf("cancelled claim retried: changed=%v err=%v", changed, err)
			}
		})
	}
}

func TestAdminDirectClaimWrites852RejectInvalidBoundaries(t *testing.T) {
	for _, operation := range []string{"retry", "cancel"} {
		for _, boundary := range []string{"nil-store", "nil-context", "cancelled-context", "empty-id"} {
			t.Run(operation+"/"+boundary, func(t *testing.T) {
				s := openTempStore(t)
				defer s.Close()
				var target *Store = s
				var ctx context.Context = context.Background()
				id := "test-claim"
				switch boundary {
				case "nil-store":
					target = nil
				case "nil-context":
					ctx = nil
				case "cancelled-context":
					var cancel context.CancelFunc
					ctx, cancel = context.WithCancel(ctx)
					cancel()
				case "empty-id":
					id = "  "
				}
				var err error
				if operation == "retry" {
					_, err = target.AdminRetryClaim(ctx, id)
				} else {
					_, err = target.AdminCancelClaim(ctx, id, "custom")
				}
				if err == nil {
					t.Fatal("expected invalid boundary rejection")
				}
			})
		}
	}
}
