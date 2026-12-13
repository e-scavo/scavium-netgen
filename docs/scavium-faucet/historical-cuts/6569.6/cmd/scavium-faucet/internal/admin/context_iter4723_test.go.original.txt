package admin

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	storesqlite "scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

// Both the persisted adapter and fallback must reject nil/canceled contexts
// before any read, mutation, or audit publication.
func TestAdmin4723MutationsRejectInvalidContexts(t *testing.T) {
	db, err := storesqlite.Open(filepath.Join(t.TempDir(), "context.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, tc := range []struct {
		name string
		svc  *SQLiteReadAdminService
	}{
		{"sqlite", NewSQLiteReadAdminService(db)},
		{"fallback", NewSQLiteReadAdminService(nil)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			canceled, cancel := context.WithCancel(context.Background())
			cancel()
			for _, ctx := range []context.Context{nil, canceled} {
				check := func(err error) {
					t.Helper()
					if err == nil {
						t.Fatal("accepted invalid context")
					}
					if ctx != nil && !errors.Is(err, context.Canceled) {
						t.Fatalf("unexpected cancellation: %v", err)
					}
				}
				_, err := tc.svc.CreateCampaign(ctx, CampaignRequest{ID: "camp4723", Name: "Campaign", Scope: "public"}, "actor")
				check(err)
				_, err = tc.svc.UpdateCampaign(ctx, "camp4723", CampaignRequest{ID: "camp4723", Name: "After", Scope: "public"}, "actor")
				check(err)
				check(tc.svc.DisableCampaign(ctx, "camp4723", "actor"))
				req := TokenRequest{ID: "token4723", Symbol: "T", Name: "Token", Type: "native", AmountWei: "1", Enabled: true}
				_, err = tc.svc.CreateToken(ctx, req, "actor")
				check(err)
				_, err = tc.svc.UpdateToken(ctx, "token4723", req, "actor")
				check(err)
				check(tc.svc.DisableToken(ctx, "token4723", "actor"))
			}
		})
	}
}
