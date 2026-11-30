package admin

import (
	"context"
	"errors"
	"testing"
)

// TestAdmin4995ActorContextPrecedence covers the entire generic fallback
// mutation family, including invalid actor and request preconditions. SQLite
// rejects cancellation before any of these validations, so the fallback must
// not leak different errors or publish state/audit for a canceled request.
func TestAdmin4995ActorContextPrecedence(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	cases := []struct {
		name string
		call func(context.Context) error
	}{
		{"create-campaign", func(c context.Context) error {
			_, e := NewInMemoryAdminService().CreateCampaign(c, CampaignRequest{RequestKey: "key"}, "")
			return e
		}},
		{"update-campaign", func(c context.Context) error {
			_, e := NewInMemoryAdminService().UpdateCampaign(c, "", CampaignRequest{RequestKey: "key"}, "")
			return e
		}},
		{"disable-campaign", func(c context.Context) error { return NewInMemoryAdminService().DisableCampaign(c, "", "") }},
		{"create-token", func(c context.Context) error {
			_, e := NewInMemoryAdminService().CreateToken(c, TokenRequest{}, "")
			return e
		}},
		{"update-token", func(c context.Context) error {
			_, e := NewInMemoryAdminService().UpdateToken(c, "", TokenRequest{}, "")
			return e
		}},
		{"disable-token", func(c context.Context) error { return NewInMemoryAdminService().DisableToken(c, "", "") }},
		{"create-invitation", func(c context.Context) error {
			_, e := NewInMemoryAdminService().CreateInvitationCode(c, InvitationCodeRequest{}, "")
			return e
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.call(ctx); !errors.Is(err, context.Canceled) {
				t.Fatalf("cancel: %v", err)
			}
			if err := tc.call(nil); err == nil {
				t.Fatal("nil context accepted")
			}
		})
	}
}
