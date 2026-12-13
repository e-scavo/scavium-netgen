package admin

import (
	"context"
	"path/filepath"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	storesqlite "scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

// A restart must use commit order, not timestamps, and must ignore unrelated
// admin audit traffic even when that traffic is newer than the mode transition.
func TestAdmin4039RestoreLastCommittedModeAcrossInstances(t *testing.T) {
	ctx := context.Background()
	db, err := storesqlite.Open(filepath.Join(t.TempDir(), "mode-order.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	a := NewSQLiteReadAdminService(db)
	b := NewSQLiteReadAdminService(db)
	for _, step := range []struct {
		svc  *SQLiteReadAdminService
		mode string
	}{
		{a, "paused"}, {b, "maintenance"}, {a, "active"}, {b, "paused"},
	} {
		if err := step.svc.SetMode(ctx, step.mode, "operator"); err != nil {
			t.Fatal(err)
		}
		if err := db.AppendAdminAudit(ctx, domain.AdminAuditEntry{Action: "unrelated_action", Actor: "operator", Target: "faucet", Detail: "active", CreatedAt: "2099-01-01T00:00:00Z"}); err != nil {
			t.Fatal(err)
		}
	}
	restarted := NewSQLiteReadAdminService(db)
	if err := restarted.RestoreAuditedMode(ctx); err != nil {
		t.Fatal(err)
	}
	if restarted.fallback.mode != "paused" {
		t.Fatalf("restored %q, want last committed paused", restarted.fallback.mode)
	}
	mode, found, err := db.LatestAuditedFaucetMode(ctx)
	if err != nil || !found || mode != "paused" {
		t.Fatalf("reader mode=%q found=%v err=%v", mode, found, err)
	}
	if len(restarted.fallback.auditLog.Recent(10)) != 0 {
		t.Fatal("recovery generated an audit")
	}
}
