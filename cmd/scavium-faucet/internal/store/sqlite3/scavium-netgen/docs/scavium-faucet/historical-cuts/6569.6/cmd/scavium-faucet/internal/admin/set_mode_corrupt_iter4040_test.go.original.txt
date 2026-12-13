package admin

import (
	"context"
	"path/filepath"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	storesqlite "scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

func TestAdmin4040CorruptLatestAuditMustNotRestoreOlderMode(t *testing.T) {
	ctx := context.Background()
	db, err := storesqlite.Open(filepath.Join(t.TempDir(), "mode-corrupt.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	writer := NewSQLiteReadAdminService(db)
	if err := writer.SetMode(ctx, "paused", "operator"); err != nil {
		t.Fatal(err)
	}
	if err := db.AppendAdminAudit(ctx, domain.AdminAuditEntry{Action: "set_mode", Actor: "operator", Target: "faucet", Detail: "invalid-mode", CreatedAt: "2026-11-28T00:00:00Z"}); err != nil {
		t.Fatal(err)
	}
	restarted := NewSQLiteReadAdminService(db)
	ctl := &modeController4029{mode: "active"}
	restarted.SetModeController(ctl)
	if err := restarted.RestoreAuditedMode(ctx); err == nil {
		t.Fatal("corrupt latest audit must fail closed")
	}
	if restarted.fallback.mode != "active" || ctl.mode != "active" {
		t.Fatal("invalid history changed runtime mode")
	}
	if len(restarted.fallback.auditLog.Recent(10)) != 0 {
		t.Fatal("recovery generated an audit")
	}
}
