package admin

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

// The fallback must use the same monotonic boundary as SQLite, even when a
// dependent campaign was disabled before this administrative token disable.
func TestAdmin5102TokenDisablePriorDisabledFutureVersion(t *testing.T) {
	s := NewInMemoryAdminService()
	future := time.Now().UTC().Add(48 * time.Hour)
	s.dynamicTokens["tok5102"] = domain.FaucetTokenCatalogEntry{ID: "tok5102", Enabled: true, UpdatedAt: time.Now().UTC()}
	s.campaigns["prior"] = domain.Campaign{ID: "prior", TokenID: "tok5102", Enabled: false, UpdatedAt: future}
	s.campaigns["active"] = domain.Campaign{ID: "active", TokenID: "tok5102", Enabled: true, UpdatedAt: time.Now().UTC()}
	if err := s.DisableToken(context.Background(), "tok5102", "operator"); err != nil {
		t.Fatal(err)
	}
	tokenAt := s.dynamicTokens["tok5102"].UpdatedAt
	if !tokenAt.After(future) {
		t.Fatalf("disable version %s did not advance beyond prior disabled campaign %s", tokenAt, future)
	}
	if !s.campaigns["active"].UpdatedAt.Equal(tokenAt) {
		t.Fatal("active dependent cascade did not share token version")
	}
	if !s.campaigns["prior"].UpdatedAt.Equal(future) {
		t.Fatal("prior disabled campaign was mutated")
	}
	logs, err := s.RecentAuditLog(context.Background(), 10)
	if err != nil || len(logs) != 1 || logs[0].Detail != "dependent_campaigns_disabled=1" {
		t.Fatalf("audit: %+v %v", logs, err)
	}
}
