package admin

import (
	"context"
	"errors"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestCampaign4738ActorRequiredAcrossBackends(t *testing.T) {
	ctx := context.Background()
	req := CampaignRequest{ID: "campaign4738", Name: "Campaign", Scope: "public", Enabled: false}
	services := []struct {
		name string
		svc  interface {
			CreateCampaign(context.Context, CampaignRequest, string) (domain.Campaign, error)
			UpdateCampaign(context.Context, string, CampaignRequest, string) (domain.Campaign, error)
		}
	}{{"memory", NewInMemoryAdminService()}, {"sqlite-facade", NewSQLiteReadAdminService(nil)}}
	for _, tc := range services {
		t.Run(tc.name, func(t *testing.T) {
			for _, actor := range []string{"", " \t "} {
				if _, err := tc.svc.CreateCampaign(ctx, req, actor); !errors.Is(err, ErrInvalidCampaign) {
					t.Fatalf("create actor=%q: %v", actor, err)
				}
				if _, err := tc.svc.UpdateCampaign(ctx, req.ID, req, actor); !errors.Is(err, ErrInvalidCampaign) {
					t.Fatalf("update actor=%q: %v", actor, err)
				}
			}
		})
	}
}

func TestCampaign4739DisableAndVerifiedActorRequired(t *testing.T) {
	ctx := context.Background()
	memory := NewInMemoryAdminService()
	sqlite := NewSQLiteReadAdminService(nil)
	for _, actor := range []string{"", " \t "} {
		if err := memory.DisableCampaign(ctx, "missing", actor); !errors.Is(err, ErrInvalidCampaign) {
			t.Fatalf("memory disable: %v", err)
		}
		if err := sqlite.DisableCampaign(ctx, "missing", actor); !errors.Is(err, ErrInvalidCampaign) {
			t.Fatalf("sqlite disable: %v", err)
		}
		if err := sqlite.DisableCampaignKey4399(ctx, "missing", actor, "key"); !errors.Is(err, ErrInvalidCampaign) {
			t.Fatalf("keyed disable: %v", err)
		}
		if err := sqlite.EnableVerifiedCampaign(ctx, "missing", actor); !errors.Is(err, ErrInvalidCampaign) {
			t.Fatalf("verified enable: %v", err)
		}
		if err := sqlite.EnableVerifiedCampaignKey4331(ctx, "missing", actor, "key"); !errors.Is(err, ErrInvalidCampaign) {
			t.Fatalf("keyed verified enable: %v", err)
		}
	}
}
