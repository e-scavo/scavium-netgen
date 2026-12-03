package sqlite

import (
	"context"
	"errors"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A replay of an already committed disable cannot certify an edited campaign
// when the existing enabled/version guards still match its original receipt.
func TestCampaign5969DisableReplayRejectsSilentMetadataDrift(t *testing.T) {
	for _, field := range []struct{ name, mutation string }{
		{"name", "UPDATE campaigns SET name='forged' WHERE id='disable5969'"},
		{"token", "UPDATE campaigns SET token_id='tampered' WHERE id='disable5969'"},
		{"scope", "UPDATE campaigns SET scope='invite' WHERE id='disable5969'"},
		{"budget", "UPDATE campaigns SET budget_wei='1234' WHERE id='disable5969'"},
		{"created", "UPDATE campaigns SET created_at='2024-01-01T00:00:00Z' WHERE id='disable5969'"},
	} {
		t.Run(field.name, func(t *testing.T) {
			ctx := context.Background()
			s := openTempStore(t)
			defer s.Close()
			if _, err := s.CreateCampaign(ctx, domain.Campaign{ID: "disable5969", Name: "original", Scope: domain.CampaignScopePublic, Enabled: true}); err != nil {
				t.Fatal(err)
			}
			replay := func() error { return s.DisableCampaignKey4399(ctx, "disable5969", "operator", "key5969") }
			if err := replay(); err != nil {
				t.Fatal(err)
			}
			if err := replay(); err != nil {
				t.Fatalf("matching replay: %v", err)
			}
			if _, err := s.db.ExecContext(ctx, field.mutation); err != nil {
				t.Fatal(err)
			}
			if err := replay(); !errors.Is(err, ErrCampaignDisableReplayStale4431) {
				t.Fatalf("silent %s drift accepted: %v", field.name, err)
			}
		})
	}
}
