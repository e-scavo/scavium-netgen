package admin

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	storesqlite "scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

type cancellingClaimReadIter4080 struct {
	ReadStore
	ControlStore
	AuditStore
	cancel context.CancelFunc
}

func (s cancellingClaimReadIter4080) GetClaim(ctx context.Context, id string) (domain.Claim, error) {
	claim, err := s.ReadStore.GetClaim(ctx, id)
	s.cancel()
	return claim, err
}
func TestAdmin4080CancelledPreflightNeverTransitions(t *testing.T) {
	db, err := storesqlite.Open(filepath.Join(t.TempDir(), "claims.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, tc := range []struct {
		name   string
		status domain.ClaimStatus
		action func(*SQLiteReadAdminService, context.Context, string) error
	}{
		{"retry", domain.ClaimStatusFailed, func(s *SQLiteReadAdminService, ctx context.Context, id string) error {
			return s.RetryClaim(ctx, id, "operator")
		}},
		{"cancel", domain.ClaimStatusQueued, func(s *SQLiteReadAdminService, ctx context.Context, id string) error {
			return s.CancelClaim(ctx, id, "operator")
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			claim := testClaim("iter4080-"+tc.name, tc.status)
			if _, err := db.CreateClaim(context.Background(), claim); err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			svc := NewSQLiteReadAdminService(cancellingClaimReadIter4080{ReadStore: db, ControlStore: db, AuditStore: db, cancel: cancel})
			if err := tc.action(svc, ctx, claim.ID); !errors.Is(err, context.Canceled) {
				t.Fatalf("want cancellation, got %v", err)
			}
			got, err := db.GetClaim(context.Background(), claim.ID)
			if err != nil {
				t.Fatal(err)
			}
			if got.Status != claim.Status {
				t.Fatalf("mutated claim: %v", got.Status)
			}
			audits, err := db.ListAdminAudit(context.Background(), 100)
			if err != nil {
				t.Fatal(err)
			}
			if len(audits) != 0 {
				t.Fatalf("unexpected audits: %d", len(audits))
			}
		})
	}
}
