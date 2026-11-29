package admin

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	storesqlite "scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

func TestAdmin4043CancelledLiveSyncPreservesMode(t *testing.T) {
	db, err := storesqlite.Open(filepath.Join(t.TempDir(), "cancel-sync.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	writer := NewSQLiteReadAdminService(db)
	follower := NewSQLiteReadAdminService(db)
	if err := writer.SetMode(context.Background(), "paused", "operator"); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := follower.SyncAuditedMode(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("err=%v", err)
	}
	if follower.fallback.mode != "active" {
		t.Fatalf("cancelled sync changed mode: %s", follower.fallback.mode)
	}
	if err := follower.SyncAuditedMode(context.Background()); err != nil {
		t.Fatal(err)
	}
	if follower.fallback.mode != "paused" {
		t.Fatalf("retry sync mode=%s", follower.fallback.mode)
	}
}
