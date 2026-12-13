package admin

import (
	"context"
	"errors"
	"math/big"
	"path/filepath"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	storesqlite "scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

type cancelCatalogRead4089 struct {
	ReadStore
	CampaignStore
	domain.FaucetTokenCatalogStore
	cancel            context.CancelFunc
	campaignMutations int
	tokenMutations    int
}

func (s *cancelCatalogRead4089) GetCampaign(ctx context.Context, id string) (domain.Campaign, error) {
	c, err := s.CampaignStore.GetCampaign(ctx, id)
	s.cancel()
	return c, err
}
func (s *cancelCatalogRead4089) GetFaucetToken(ctx context.Context, id string) (domain.FaucetTokenCatalogEntry, error) {
	v, err := s.FaucetTokenCatalogStore.GetFaucetToken(ctx, id)
	s.cancel()
	return v, err
}
func (s *cancelCatalogRead4089) UpdateCampaignWithAudit(context.Context, domain.Campaign, string) (domain.Campaign, error) {
	s.campaignMutations++
	return domain.Campaign{}, errors.New("unexpected mutation")
}
func (s *cancelCatalogRead4089) DisableCampaignWithAudit(context.Context, string, string) error {
	s.campaignMutations++
	return errors.New("unexpected mutation")
}
func (s *cancelCatalogRead4089) UpdateFaucetTokenWithAudit(context.Context, domain.FaucetTokenCatalogEntry, string) (domain.FaucetTokenCatalogEntry, error) {
	s.tokenMutations++
	return domain.FaucetTokenCatalogEntry{}, errors.New("unexpected mutation")
}
func (s *cancelCatalogRead4089) DisableTokenWithAudit(context.Context, string, string) error {
	s.tokenMutations++
	return errors.New("unexpected mutation")
}

func TestAdmin4089CatalogCancelAfterReadBeforeMutation(t *testing.T) {
	db, err := storesqlite.Open(filepath.Join(t.TempDir(), "catalog.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	base := context.Background()
	campaign, err := db.CreateCampaignWithAudit(base, domain.Campaign{ID: "cancel-campaign-4089", Name: "original", Scope: domain.CampaignScopePublic}, "operator")
	if err != nil {
		t.Fatal(err)
	}
	token, err := db.CreateFaucetTokenWithAudit(base, domain.FaucetTokenCatalogEntry{ID: "cancel-token-4089", Symbol: "CANCEL", Name: "Cancel", Type: "native", AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(10)}, "operator")
	if err != nil {
		t.Fatal(err)
	}
	_ = campaign
	_ = token
	for _, tc := range []struct {
		name   string
		action func(*SQLiteReadAdminService, context.Context) error
	}{
		{"campaign-disable", func(s *SQLiteReadAdminService, ctx context.Context) error {
			return s.DisableCampaign(ctx, "cancel-campaign-4089", "operator")
		}},
		{"token-disable", func(s *SQLiteReadAdminService, ctx context.Context) error {
			return s.DisableToken(ctx, "cancel-token-4089", "operator")
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(base)
			defer cancel()
			wrapped := &cancelCatalogRead4089{ReadStore: db, CampaignStore: db, FaucetTokenCatalogStore: db, cancel: cancel}
			err := tc.action(NewSQLiteReadAdminService(wrapped), ctx)
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("want cancellation, got %v", err)
			}
			if wrapped.campaignMutations != 0 || wrapped.tokenMutations != 0 {
				t.Fatal("mutation invoked after cancellation")
			}
		})
	}
}
