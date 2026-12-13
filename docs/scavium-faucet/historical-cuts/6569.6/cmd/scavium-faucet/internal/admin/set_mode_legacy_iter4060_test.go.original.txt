package admin

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	storesqlite "scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

// A real SQLite adapter deliberately hides the CAS methods while retaining
// durable audit and mode-recovery capabilities.
type modeLegacy4060 struct {
	ReadStore
	AuditStore
	interfaceModeReader4060
}
type interfaceModeReader4060 interface {
	LatestAuditedFaucetMode(context.Context) (string, bool, error)
}

func TestAdmin4060RealSQLiteLegacyModeAdapterFailsClosed(t *testing.T) {
	db, err := storesqlite.Open(filepath.Join(t.TempDir(), "mode.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	adapter := &modeLegacy4060{ReadStore: db, AuditStore: db, interfaceModeReader4060: db}
	svc := NewSQLiteReadAdminService(adapter)
	ctl := &modeController4029{mode: "active"}
	svc.SetModeController(ctl)
	for _, mode := range []string{"paused", "maintenance", "active"} {
		if err := svc.SetMode(context.Background(), mode, "operator"); !errors.Is(err, ErrAtomicAuditRequired) {
			t.Fatalf("mode %s: %v", mode, err)
		}
	}
	audits, err := db.ListAdminAudit(context.Background(), 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(audits) != 0 || ctl.mode != "active" || svc.fallback.mode != "active" || len(svc.fallback.auditLog.Recent(20)) != 0 {
		t.Fatalf("partial state: audits=%d ctl=%s mode=%s", len(audits), ctl.mode, svc.fallback.mode)
	}
	direct := NewSQLiteReadAdminService(db)
	if err := direct.SetMode(context.Background(), "paused", "operator"); err != nil {
		t.Fatal(err)
	}
	audits, err = db.ListAdminAudit(context.Background(), 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(audits) != 1 || audits[0].Detail != "paused" {
		t.Fatalf("atomic path audits=%+v", audits)
	}
}
