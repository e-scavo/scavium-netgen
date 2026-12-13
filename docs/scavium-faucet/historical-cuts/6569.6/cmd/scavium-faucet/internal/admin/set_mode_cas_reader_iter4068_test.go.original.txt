package admin

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	storesqlite "scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

type modeCASNoReader4068 struct {
	ReadStore
	AuditStore
	modeCAS4068
}
type modeCAS4068 interface {
	LatestAuditedFaucetModeVersion(context.Context) (int64, error)
	AppendFaucetModeIfVersion(context.Context, int64, domain.AdminAuditEntry) (bool, error)
}

func TestAdmin4068CASWithoutRecoveryReaderRejectsBeforeCommit(t *testing.T) {
	db, err := storesqlite.Open(filepath.Join(t.TempDir(), "mode.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	adapter := &modeCASNoReader4068{ReadStore: db, AuditStore: db, modeCAS4068: db}
	svc := NewSQLiteReadAdminService(adapter)
	ctl := &modeController4029{mode: "active"}
	svc.SetModeController(ctl)
	for i := 0; i < 3; i++ {
		if err := svc.SetMode(context.Background(), "paused", "operator"); !errors.Is(err, ErrAtomicAuditRequired) {
			t.Fatalf("attempt %d: %v", i, err)
		}
	}
	audits, err := db.ListAdminAudit(context.Background(), 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(audits) != 0 || ctl.mode != "active" || svc.fallback.mode != "active" {
		t.Fatalf("partial state: audits=%d ctl=%s mode=%s", len(audits), ctl.mode, svc.fallback.mode)
	}
	if err := NewSQLiteReadAdminService(db).SetMode(context.Background(), "paused", "operator"); err != nil {
		t.Fatal(err)
	}
	audits, err = db.ListAdminAudit(context.Background(), 20)
	if err != nil || len(audits) != 1 {
		t.Fatalf("full adapter: audits=%d err=%v", len(audits), err)
	}
}
