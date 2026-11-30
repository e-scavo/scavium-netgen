package admin

import (
	"context"
	"errors"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
)

// TestAdmin4999DisableReplayParity ensures a second disable does not forge a
// successful state transition, bump the version, or manufacture audit rows.
// This mirrors SQLite's UPDATE ... WHERE enabled = 1 and RowsAffected check.
func TestAdmin4999DisableReplayParity(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		name    string
		setup   func(*InMemoryAdminService)
		disable func(*InMemoryAdminService) error
		version func(*InMemoryAdminService) string
	}{
		{"campaign", func(s *InMemoryAdminService) {
			s.campaigns["camp4999"] = domain.Campaign{ID: "camp4999", Enabled: true}
		}, func(s *InMemoryAdminService) error { return s.DisableCampaign(ctx, "camp4999", "operator") }, func(s *InMemoryAdminService) string { return s.campaigns["camp4999"].UpdatedAt.String() }},
		{"token", func(s *InMemoryAdminService) {
			s.dynamicTokens["tok4999"] = domain.FaucetTokenCatalogEntry{ID: "tok4999", Enabled: true}
		}, func(s *InMemoryAdminService) error { return s.DisableToken(ctx, "tok4999", "operator") }, func(s *InMemoryAdminService) string { return s.dynamicTokens["tok4999"].UpdatedAt.String() }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := NewInMemoryAdminService()
			tc.setup(s)
			if err := tc.disable(s); err != nil {
				t.Fatal(err)
			}
			version := tc.version(s)
			logs, err := s.RecentAuditLog(ctx, 10)
			if err != nil {
				t.Fatal(err)
			}
			if len(logs) != 1 {
				t.Fatalf("first disable audit count=%d", len(logs))
			}
			if err := tc.disable(s); !errors.Is(err, ErrNotFound) {
				t.Fatalf("replay error=%v want not found", err)
			}
			if tc.version(s) != version {
				t.Fatal("replay advanced version")
			}
			logs, err = s.RecentAuditLog(ctx, 10)
			if err != nil {
				t.Fatal(err)
			}
			if len(logs) != 1 {
				t.Fatalf("replay audit count=%d", len(logs))
			}
		})
	}
}
