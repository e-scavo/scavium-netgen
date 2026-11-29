package admin

import (
	"context"
	"errors"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

type cancelledPersistedReads4026 struct {
	ReadStore
	domain.FaucetTokenCatalogStore
	cancel context.CancelFunc
}

func (s *cancelledPersistedReads4026) ListAdminClaims(context.Context, int, int) ([]domain.Claim, error) {
	s.cancel()
	return []domain.Claim{{ID: "stale"}}, nil
}
func (s *cancelledPersistedReads4026) GetClaim(context.Context, string) (domain.Claim, error) {
	s.cancel()
	return domain.Claim{ID: "stale"}, nil
}
func (s *cancelledPersistedReads4026) ListFaucetTokens(context.Context, bool, int, int) ([]domain.FaucetTokenCatalogEntry, error) {
	s.cancel()
	return []domain.FaucetTokenCatalogEntry{{ID: "stale"}}, nil
}
func TestPersistedReads4026CancelAfterBackendSuccess(t *testing.T) {
	for _, tc := range []struct {
		name string
		call func(*SQLiteReadAdminService, context.Context) error
	}{
		{"claims", func(s *SQLiteReadAdminService, ctx context.Context) error {
			_, err := s.ListClaims(ctx, 10, 0)
			return err
		}},
		{"claim", func(s *SQLiteReadAdminService, ctx context.Context) error {
			_, _, err := s.GetClaim(ctx, "stale")
			return err
		}},
		{"tokens", func(s *SQLiteReadAdminService, ctx context.Context) error {
			_, err := s.ListTokens(ctx, true, 10, 0)
			return err
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			svc := NewSQLiteReadAdminService(&cancelledPersistedReads4026{cancel: cancel})
			if err := tc.call(svc, ctx); !errors.Is(err, context.Canceled) {
				t.Fatalf("want context.Canceled, got %v", err)
			}
		})
	}
}
