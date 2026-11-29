package sqlite

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

func TestCampaign4511AuditedUpdateVersionMonotonic(t *testing.T) {
	for _, key := range []string{"", "campaign4511"} {
		s := openTempStore(t)
		ctx := context.Background()
		now := time.Now().UTC()
		id := "campaign4511"
		_, err := s.CreateCampaign(ctx, domain.Campaign{ID: id, Name: "Before", Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now})
		if err != nil {
			t.Fatal(err)
		}
		future := formatTime(now.Add(72 * time.Hour))
		if _, err = s.db.ExecContext(ctx, `UPDATE campaigns SET updated_at=? WHERE id=?`, future, id); err != nil {
			t.Fatal(err)
		}
		c, err := s.GetCampaign(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		c.Name = "After"
		var updated domain.Campaign
		if key == "" {
			updated, err = s.UpdateCampaignWithAudit(ctx, c, "operator")
		} else {
			updated, err = s.UpdateCampaignKey4402(ctx, c, "operator", key)
		}
		if err != nil {
			t.Fatal(err)
		}
		previous, err := parseTime(future)
		if err != nil {
			t.Fatal(err)
		}
		if !updated.UpdatedAt.After(previous) {
			t.Fatalf("campaign update version regressed: %s <= %s", updated.UpdatedAt, previous)
		}
		if key != "" {
			replay, e := s.UpdateCampaignKey4402(ctx, c, "operator", key)
			if e != nil || !replay.UpdatedAt.Equal(updated.UpdatedAt) {
				t.Fatalf("replay %v %v", replay.UpdatedAt, e)
			}
		}
		s.Close()
	}
}

func TestToken4512AuditedUpdateVersionMonotonic(t *testing.T) {
	for _, key := range []string{"", "token4512"} {
		s := openTempStore(t)
		ctx := context.Background()
		id := "token4512"
		seedToken4459(t, s, id)
		future := formatTime(time.Now().UTC().Add(96 * time.Hour))
		if _, err := s.db.ExecContext(ctx, `UPDATE faucet_tokens SET updated_at=? WHERE id=?`, future, id); err != nil {
			t.Fatal(err)
		}
		token, err := s.GetFaucetToken(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		token.Metadata = "edited"
		var updated domain.FaucetTokenCatalogEntry
		if key == "" {
			updated, err = s.UpdateFaucetTokenWithAudit(ctx, token, "operator")
		} else {
			updated, err = s.UpdateFaucetTokenWithAuditKey(ctx, token, "operator", key)
		}
		if err != nil {
			t.Fatal(err)
		}
		previous, err := parseTime(future)
		if err != nil {
			t.Fatal(err)
		}
		if !updated.UpdatedAt.After(previous) {
			t.Fatalf("token update version regressed: %s <= %s", updated.UpdatedAt, previous)
		}
		if key != "" {
			replay, e := s.UpdateFaucetTokenWithAuditKey(ctx, token, "operator", key)
			if e != nil || !replay.UpdatedAt.Equal(updated.UpdatedAt) {
				t.Fatalf("replay %v %v", replay.UpdatedAt, e)
			}
		}
		s.Close()
	}
}
