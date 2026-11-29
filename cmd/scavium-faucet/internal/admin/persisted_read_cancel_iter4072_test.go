package admin

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/abuse"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

type cancelledExtraReads4072 struct {
	ReadStore
	CampaignStore
	RuntimePolicyStore
	BlocklistStore
	domain.FaucetTokenRegistrationStore
	cancel context.CancelFunc
}

func (s *cancelledExtraReads4072) ListAdminBlocklist(context.Context) ([]abuse.BlocklistEntry, error) {
	s.cancel()
	return []abuse.BlocklistEntry{}, nil
}
func (s *cancelledExtraReads4072) ListCampaigns(context.Context, int, int) ([]domain.Campaign, error) {
	s.cancel()
	return []domain.Campaign{}, nil
}
func (s *cancelledExtraReads4072) GetRuntimePolicy(context.Context) (domain.RuntimePolicy, error) {
	s.cancel()
	return domain.RuntimePolicy{}, nil
}
func (s *cancelledExtraReads4072) ListTokenRegistrations(context.Context, domain.TokenRegistrationStatus, int, int) ([]domain.FaucetTokenRegistration, error) {
	s.cancel()
	return []domain.FaucetTokenRegistration{}, nil
}
func (s *cancelledExtraReads4072) ListCampaignsByOwner(context.Context, common.Address, int, int) ([]domain.Campaign, error) {
	s.cancel()
	return []domain.Campaign{}, nil
}

func TestAdmin4072LateCancellationInPersistentReads(t *testing.T) {
	tests := []struct {
		name string
		call func(*SQLiteReadAdminService, context.Context) error
	}{
		{"blocklist", func(s *SQLiteReadAdminService, ctx context.Context) error { _, err := s.BlocklistList(ctx); return err }},
		{"campaigns", func(s *SQLiteReadAdminService, ctx context.Context) error {
			_, err := s.ListCampaigns(ctx, 10, 0)
			return err
		}},
		{"runtime_policy", func(s *SQLiteReadAdminService, ctx context.Context) error { _, err := s.RuntimePolicy(ctx); return err }},
		{"registrations", func(s *SQLiteReadAdminService, ctx context.Context) error {
			_, err := s.ListTokenRegistrations(ctx, "", 10, 0)
			return err
		}},
		{"owner_campaigns", func(s *SQLiteReadAdminService, ctx context.Context) error {
			_, err := s.ListOwnerCampaigns(ctx, common.HexToAddress("0x1234"), 10, 0)
			return err
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			svc := NewSQLiteReadAdminService(&cancelledExtraReads4072{cancel: cancel})
			if err := tc.call(svc, ctx); !errors.Is(err, context.Canceled) {
				t.Fatalf("want cancellation, got %v", err)
			}
		})
	}
}
