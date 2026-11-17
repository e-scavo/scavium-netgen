package sqlite

import (
	"context"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/abuse"
)

// The read and direct-write administrative APIs must fail closed on invalid
// infrastructure, rather than panic or silently accept an invalid mutation.
func TestAdminBlocklist854BoundaryMatrix(t *testing.T) {
	healthy := openTempStore(t)
	defer healthy.Close()
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	cases := []struct {
		name  string
		store *Store
		ctx   context.Context
	}{
		{"nil-store", nil, context.Background()},
		{"uninitialized-store", &Store{}, context.Background()},
		{"nil-context", healthy, nil},
		{"cancelled-context", healthy, cancelled},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			operations := []struct {
				name string
				run  func() error
			}{
				{"audit-list", func() error { _, err := tc.store.ListAdminAudit(tc.ctx, 10); return err }},
				{"blocklist-list", func() error { _, err := tc.store.ListAdminBlocklist(tc.ctx); return err }},
				{"blocklist-check", func() error { _, _, err := tc.store.IsBlocked(tc.ctx, abuse.KeyTypeIP, "203.0.113.9"); return err }},
				{"blocklist-add", func() error { return tc.store.AdminBlocklistAdd(tc.ctx, abuse.KeyTypeIP, "203.0.113.9", "test") }},
				{"blocklist-remove", func() error { return tc.store.AdminBlocklistRemove(tc.ctx, abuse.KeyTypeIP, "203.0.113.9") }},
			}
			for _, op := range operations {
				t.Run(op.name, func(t *testing.T) {
					if err := op.run(); err == nil {
						t.Fatal("invalid administrative boundary accepted")
					}
				})
			}
		})
	}
}

func TestAdminBlocklist854RemoveRejectsEmptyTargetWithoutMutation(t *testing.T) {
	store := openTempStore(t)
	defer store.Close()
	ctx := context.Background()
	if err := store.AdminBlocklistAdd(ctx, abuse.KeyTypeIP, "203.0.113.9", "test"); err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{"", "   "} {
		if err := store.AdminBlocklistRemove(ctx, abuse.KeyTypeIP, value); err == nil {
			t.Fatalf("empty target %q accepted", value)
		}
	}
	blocked, _, err := store.IsBlocked(ctx, abuse.KeyTypeIP, "203.0.113.9")
	if err != nil || !blocked {
		t.Fatalf("existing blocklist entry lost: blocked=%v err=%v", blocked, err)
	}
	if err := store.AdminBlocklistRemove(ctx, abuse.KeyTypeIP, "203.0.113.9"); err != nil {
		t.Fatal(err)
	}
	blocked, _, err = store.IsBlocked(ctx, abuse.KeyTypeIP, "203.0.113.9")
	if err != nil || blocked {
		t.Fatalf("valid remove failed: blocked=%v err=%v", blocked, err)
	}
}
