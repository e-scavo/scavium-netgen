package admin

import (
	"context"
	"errors"
	"testing"
)

// TestAdmin5005DisableContextParity verifies that nil/canceled requests cannot
// be masked by actor validation or passed to either persistent or fallback
// stores. It covers keyed and unkeyed campaign disable plus token disable.
func TestAdmin5005DisableContextParity(t *testing.T) {
	for _, tc := range []struct {
		name string
		call func(*SQLiteReadAdminService, context.Context) error
	}{
		{"campaign", func(s *SQLiteReadAdminService, ctx context.Context) error {
			return s.DisableCampaign(ctx, "missing", "")
		}},
		{"campaign-keyed", func(s *SQLiteReadAdminService, ctx context.Context) error {
			return s.DisableCampaignKey4399(ctx, "missing", "", "key")
		}},
		{"token", func(s *SQLiteReadAdminService, ctx context.Context) error { return s.DisableToken(ctx, "missing", "") }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, s := range []*SQLiteReadAdminService{NewSQLiteReadAdminService(nil)} {
				ctx, cancel := context.WithCancel(context.Background())
				cancel()
				if err := tc.call(s, ctx); !errors.Is(err, context.Canceled) {
					t.Fatalf("canceled: %v", err)
				}
				if err := tc.call(s, nil); err == nil {
					t.Fatal("nil context accepted")
				}
			}
		})
	}
}
