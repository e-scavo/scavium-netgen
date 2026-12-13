package admin

import (
	"context"
	"errors"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	storesqlite "scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

type modeConflict4057 struct {
	*storesqlite.Store
	collided bool
}

func (s *modeConflict4057) AppendFaucetModeIfVersion(ctx context.Context, version int64, entry domain.AdminAuditEntry) (bool, error) {
	if !s.collided {
		s.collided = true
		winner := domain.AdminAuditEntry{Action: "set_mode", Actor: "other", Target: "faucet", Detail: "maintenance", CreatedAt: time.Now().UTC().Format(time.RFC3339Nano)}
		ok, err := s.Store.AppendFaucetModeIfVersion(ctx, version, winner)
		if err != nil || !ok {
			return false, err
		}
	}
	return s.Store.AppendFaucetModeIfVersion(ctx, version, entry)
}
func TestAdmin4057CASConflictReconcilesWinnerWithoutDuplicate(t *testing.T) {
	db, err := testfixture.Open(t, filepath.Join(t.TempDir(), "mode.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	wrapped := &modeConflict4057{Store: db}
	svc := NewSQLiteReadAdminService(wrapped)
	ctl := &modeController4029{mode: "active"}
	svc.SetModeController(ctl)
	err = svc.SetMode(context.Background(), "paused", "operator")
	if !errors.Is(err, ErrModeConflict) {
		t.Fatalf("conflict=%v", err)
	}
	if svc.fallback.mode != "maintenance" || ctl.mode != "maintenance" {
		t.Fatalf("stale local mode=%s controller=%s", svc.fallback.mode, ctl.mode)
	}
	audits, err := db.ListAdminAudit(context.Background(), 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(audits) != 1 || audits[0].Detail != "maintenance" {
		t.Fatalf("audits=%+v", audits)
	}
	if len(svc.fallback.auditLog.Recent(10)) != 0 {
		t.Fatal("losing writer created local audit")
	}
}
