package admin

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	storesqlite "scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

func TestAdmin4281ModeConflictRefreshesLocalController(t *testing.T) {
	db, err := storesqlite.Open(filepath.Join(t.TempDir(), "mode.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	winner := NewSQLiteReadAdminService(db)
	loser := NewSQLiteReadAdminService(db)
	ctl := &modeController4029{mode: "active"}
	loser.SetModeController(ctl)
	if err := winner.SetModeWithAuditKey(ctx, "maintenance", "operator", "winner-4281"); err != nil {
		t.Fatal(err)
	}
	if err := loser.SetModeWithAuditKey(ctx, "paused", "operator", "winner-4281"); !errors.Is(err, ErrModeRequestConflict) {
		t.Fatalf("expected conflict: %v", err)
	}
	if ctl.mode != "maintenance" || loser.fallback.mode != "maintenance" {
		t.Fatalf("stale local mode: ctl=%q fallback=%q", ctl.mode, loser.fallback.mode)
	}
	audits, err := db.ListAdminAudit(ctx, 10)
	if err != nil || len(audits) != 1 {
		t.Fatalf("audit count %d err %v", len(audits), err)
	}
}
