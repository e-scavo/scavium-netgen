package admin

import (
	"context"
	"path/filepath"
	"testing"

	storesqlite "scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

// A live instance can explicitly reconcile an externally committed mode.
// This does not claim automatic multiprocess coherence.
func TestAdmin4042LiveModeReconciliation(t *testing.T) {
	ctx := context.Background()
	db, err := storesqlite.Open(filepath.Join(t.TempDir(), "live-mode.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	writer := NewSQLiteReadAdminService(db)
	follower := NewSQLiteReadAdminService(db)
	for _, mode := range []string{"paused", "maintenance", "active"} {
		if err := writer.SetMode(ctx, mode, "operator"); err != nil {
			t.Fatal(err)
		}
		if follower.fallback.mode == mode && mode != "active" {
			t.Fatalf("follower unexpectedly changed to %s without reconciliation", mode)
		}
		if err := follower.SyncAuditedMode(ctx); err != nil {
			t.Fatal(err)
		}
		if follower.fallback.mode != mode {
			t.Fatalf("follower=%s want=%s", follower.fallback.mode, mode)
		}
		if len(follower.fallback.auditLog.Recent(10)) != 0 {
			t.Fatal("sync must not append audit")
		}
	}
}
