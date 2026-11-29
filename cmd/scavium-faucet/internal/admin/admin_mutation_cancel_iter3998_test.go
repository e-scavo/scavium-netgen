package admin

import (
	"context"
	"errors"
	"testing"
)

// Iter3998: administrative mutations must not publish state or audit under canceled requests.
func TestAdmin3998CanceledMutationsAreAtomic(t *testing.T) {
	s := NewInMemoryAdminService()
	live := context.Background()
	campaign := CampaignRequest{ID: "admin3998", Name: "Original", TokenID: "token3998", Scope: "public", Enabled: true}
	token := TokenRequest{ID: "token3998", Name: "Token", Symbol: "TST", Type: "erc20", Address: "0x3333333333333333333333333333333333333333", Decimals: 18, AmountWei: "100", Enabled: true}
	ctx, cancel := context.WithCancel(live)
	cancel()
	for _, tc := range []struct {
		name string
		run  func(context.Context) error
	}{
		{"create campaign", func(c context.Context) error { _, e := s.CreateCampaign(c, campaign, "actor"); return e }},
		{"create token", func(c context.Context) error { _, e := s.CreateToken(c, token, "actor"); return e }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.run(ctx); !errors.Is(err, context.Canceled) {
				t.Fatalf("canceled operation: %v", err)
			}
			if err := tc.run(nil); err == nil {
				t.Fatal("nil context accepted")
			}
		})
	}
	if _, err := s.CreateCampaign(live, campaign, "actor"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateToken(live, token, "actor"); err != nil {
		t.Fatal(err)
	}
	// The token request is deliberately validated independently of this test's
	// cancellation assertion; canceled calls must be rejected even when input is valid.
	for _, tc := range []struct {
		name string
		run  func(context.Context) error
	}{
		{"update campaign", func(c context.Context) error {
			r := campaign
			r.Name = "Modified"
			_, e := s.UpdateCampaign(c, r.ID, r, "actor")
			return e
		}},
		{"disable campaign", func(c context.Context) error { return s.DisableCampaign(c, campaign.ID, "actor") }},
		{"update token", func(c context.Context) error { _, e := s.UpdateToken(c, token.ID, token, "actor"); return e }},
		{"disable token", func(c context.Context) error { return s.DisableToken(c, token.ID, "actor") }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.run(ctx); !errors.Is(err, context.Canceled) {
				t.Fatalf("canceled operation: %v", err)
			}
			if err := tc.run(nil); err == nil {
				t.Fatal("nil context accepted")
			}
		})
	}
	rows, err := s.ListCampaigns(live, 10, 0)
	if err != nil || len(rows) != 1 || rows[0].Name != "Original" || !rows[0].Enabled {
		t.Fatalf("state changed: %v %v", rows, err)
	}
	audits, err := s.RecentAuditLog(live, 100)
	if err != nil || len(audits) != 2 {
		t.Fatalf("unexpected audits: %v %v", audits, err)
	}
}
