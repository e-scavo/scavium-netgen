package admin

import (
	"context"
	"errors"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Imported legacy state must not produce an audit for a disable that SQLite
// would reject as an impossible creation/version chronology. Check both active
// and already-disabled dependent campaigns before any part of the cascade.
func TestAdmin5110TokenDisableChronologyAtomicity(t *testing.T) {
	for _, tc := range []struct {
		name                        string
		corruptToken, corruptActive bool
	}{
		{name: "token", corruptToken: true},
		{name: "active_campaign", corruptActive: true},
		{name: "previously_disabled_campaign"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := NewInMemoryAdminService()
			now := time.Now().UTC()
			token := domain.FaucetTokenCatalogEntry{ID: "tok5110", Enabled: true, CreatedAt: now.Add(-time.Hour), UpdatedAt: now}
			if tc.corruptToken {
				token.CreatedAt = now.Add(time.Hour)
			}
			s.dynamicTokens[token.ID] = token
			active := domain.Campaign{ID: "active", TokenID: token.ID, Enabled: true, CreatedAt: now.Add(-time.Hour), UpdatedAt: now}
			prior := domain.Campaign{ID: "prior", TokenID: token.ID, Enabled: false, CreatedAt: now.Add(-time.Hour), UpdatedAt: now}
			if tc.corruptActive {
				active.CreatedAt = now.Add(time.Hour)
			} else if !tc.corruptToken {
				prior.CreatedAt = now.Add(time.Hour)
			}
			s.campaigns[active.ID] = active
			s.campaigns[prior.ID] = prior
			if err := s.DisableToken(context.Background(), token.ID, "operator"); !errors.Is(err, ErrInvalidCampaign) {
				t.Fatalf("want chronology refusal, got %v", err)
			}
			if got := s.dynamicTokens[token.ID]; got != token {
				t.Fatalf("token mutated: %+v", got)
			}
			if got := s.campaigns[active.ID]; got != active {
				t.Fatalf("active campaign mutated: %+v", got)
			}
			if got := s.campaigns[prior.ID]; got != prior {
				t.Fatalf("prior campaign mutated: %+v", got)
			}
			logs, err := s.RecentAuditLog(context.Background(), 10)
			if err != nil || len(logs) != 0 {
				t.Fatalf("unexpected audit: %v %+v", err, logs)
			}
		})
	}
}
