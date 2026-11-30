package admin

import (
	"context"
	"errors"
	"github.com/ethereum/go-ethereum/common"
	"testing"
)

// TestAdmin4977MutationPreflight verifies that fallback mutations reject
// cancellation before request validation, clock reads, or state publication.
func TestAdmin4977MutationPreflight(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	for _, tc := range []struct {
		name string
		call func(context.Context) error
	}{
		{"create-campaign", func(c context.Context) error {
			_, e := NewInMemoryAdminService().CreateCampaign(c, CampaignRequest{}, "actor")
			return e
		}},
		{"update-campaign", func(c context.Context) error {
			_, e := NewInMemoryAdminService().UpdateCampaign(c, "missing", CampaignRequest{}, "actor")
			return e
		}},
		{"create-token", func(c context.Context) error {
			_, e := NewInMemoryAdminService().CreateToken(c, TokenRequest{}, "actor")
			return e
		}},
		{"update-token", func(c context.Context) error {
			_, e := NewInMemoryAdminService().UpdateToken(c, "missing", TokenRequest{}, "actor")
			return e
		}},
		{"create-invitation", func(c context.Context) error {
			_, e := NewInMemoryAdminService().CreateInvitationCode(c, InvitationCodeRequest{}, "actor")
			return e
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.call(ctx); !errors.Is(err, context.Canceled) {
				t.Fatalf("canceled context: got %v", err)
			}
			if err := tc.call(nil); err == nil {
				t.Fatal("nil context accepted")
			}
		})
	}
}

func TestAdmin4978OwnerMutationPreflight(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	for _, tc := range []struct {
		name string
		call func(context.Context) error
	}{
		{"create-owner", func(c context.Context) error {
			_, e := NewInMemoryAdminService().CreateOwnerCampaign(c, common.Address{}, CampaignRequest{}, "actor")
			return e
		}},
		{"update-owner", func(c context.Context) error {
			_, e := NewInMemoryAdminService().UpdateOwnerCampaign(c, common.Address{}, "missing", CampaignRequest{}, "actor")
			return e
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.call(ctx); !errors.Is(err, context.Canceled) {
				t.Fatalf("canceled: %v", err)
			}
			if err := tc.call(nil); err == nil {
				t.Fatal("nil context accepted")
			}
		})
	}
}
