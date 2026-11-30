package admin

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	storesqlite "scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

// Iter4973: a missing persistent capability must not mask cancellation, and
// nil contexts must never panic in either the persistent or fallback path.
func TestAdmin4973ListContextParity(t *testing.T) {
	db, err := storesqlite.Open(filepath.Join(t.TempDir(), "parity.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	cases := []struct {
		name string
		svc  *SQLiteReadAdminService
	}{
		{"persistent", NewSQLiteReadAdminService(db)},
		{"missing-capability", NewSQLiteReadAdminService(incompleteReads4668{ReadStore: db, AuditStore: db})},
		{"fallback", NewSQLiteReadAdminService(readsOnly4668{})},
	}
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for _, check := range []struct {
				name string
				call func(context.Context) error
			}{
				{"campaigns", func(ctx context.Context) error { _, err := tc.svc.ListCampaigns(ctx, 10, 0); return err }},
				{"registrations", func(ctx context.Context) error { _, err := tc.svc.ListTokenRegistrations(ctx, "", 10, 0); return err }},
				{"tokens", func(ctx context.Context) error { _, err := tc.svc.ListTokens(ctx, true, 10, 0); return err }},
				{"claims", func(ctx context.Context) error { _, err := tc.svc.ListClaims(ctx, 10, 0); return err }},
				{"claim", func(ctx context.Context) error { _, _, err := tc.svc.GetClaim(ctx, "missing"); return err }},
			} {
				t.Run(check.name, func(t *testing.T) {
					if err := check.call(nil); err == nil {
						t.Fatal("nil context accepted")
					}
					if err := check.call(canceled); !errors.Is(err, context.Canceled) {
						t.Fatalf("cancellation: %v", err)
					}
				})
			}
		})
	}
}
