package admin

import (
	"context"
	"path/filepath"
	"testing"

	storesqlite "scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

func TestAdmin4033RestoreAuditedModeAfterRestart(t *testing.T) {
	ctx := context.Background()
	db, err := storesqlite.Open(filepath.Join(t.TempDir(), "mode.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	first := NewSQLiteReadAdminService(db)
	if err := first.SetMode(ctx, "paused", "operator"); err != nil {
		t.Fatal(err)
	}
	restarted := NewSQLiteReadAdminService(db)
	if restarted.fallback.mode != "active" {
		t.Fatal("unexpected initial mode")
	}
	if err := restarted.RestoreAuditedMode(ctx); err != nil {
		t.Fatal(err)
	}
	if restarted.fallback.mode != "paused" {
		t.Fatalf("restored mode=%q", restarted.fallback.mode)
	}
	if len(restarted.fallback.auditLog.Recent(10)) != 0 {
		t.Fatal("recovery must not duplicate audit")
	}
	if err := restarted.SetMode(ctx, "active", "operator"); err != nil {
		t.Fatal(err)
	}
	third := NewSQLiteReadAdminService(db)
	if err := third.RestoreAuditedMode(ctx); err != nil {
		t.Fatal(err)
	}
	if third.fallback.mode != "active" {
		t.Fatalf("latest restored mode=%q", third.fallback.mode)
	}
}
