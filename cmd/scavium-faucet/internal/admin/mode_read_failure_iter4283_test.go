package admin

import (
	"context"
	"errors"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"strings"
	"testing"

	storesqlite "scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

type modeReadFailure4283 struct {
	*storesqlite.Store
	remaining int
}

func (s *modeReadFailure4283) LatestAuditedFaucetMode(ctx context.Context) (string, bool, error) {
	if s.remaining > 0 {
		s.remaining--
		return "", false, errors.New("injected postcommit read outage")
	}
	return s.Store.LatestAuditedFaucetMode(ctx)
}

func TestAdmin4283CommittedModeReplaysAfterPostcommitReadFailure(t *testing.T) {
	db, err := testfixture.Open(t, filepath.Join(t.TempDir(), "mode.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	adapter := &modeReadFailure4283{Store: db, remaining: 2}
	svc := NewSQLiteReadAdminService(adapter)
	ctl := &modeController4029{mode: "active"}
	svc.SetModeController(ctl)
	ctx := context.Background()
	err = svc.SetModeWithAuditKey(ctx, "paused", "operator", "postcommit-read-4283")
	if err == nil || !strings.Contains(err.Error(), "reconciliation required") {
		t.Fatalf("expected reconciliation error, got %v", err)
	}
	if ctl.mode != "active" {
		t.Fatalf("unexpected local publication after failed read: %s", ctl.mode)
	}
	mode, found, err := db.LatestAuditedFaucetMode(ctx)
	if err != nil || !found || mode != "paused" {
		t.Fatalf("durable mode=%q found=%v err=%v", mode, found, err)
	}
	if err := svc.SetModeWithAuditKey(ctx, "paused", "operator", "postcommit-read-4283"); err != nil {
		t.Fatalf("replay reconciliation: %v", err)
	}
	if ctl.mode != "paused" || svc.fallback.mode != "paused" {
		t.Fatalf("replay failed to publish durable mode: ctl=%q fallback=%q", ctl.mode, svc.fallback.mode)
	}
	audits, err := db.ListAdminAudit(ctx, 10)
	if err != nil || len(audits) != 1 {
		t.Fatalf("duplicate audit: count=%d err=%v", len(audits), err)
	}
}

func TestAdmin4284ConflictReconcilesAfterTransientReadFailure(t *testing.T) {
	db, err := testfixture.Open(t, filepath.Join(t.TempDir(), "mode.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	winner := NewSQLiteReadAdminService(db)
	if err := winner.SetModeWithAuditKey(ctx, "maintenance", "operator", "conflict-read-4284"); err != nil {
		t.Fatal(err)
	}
	adapter := &modeReadFailure4283{Store: db, remaining: 1}
	loser := NewSQLiteReadAdminService(adapter)
	ctl := &modeController4029{mode: "active"}
	loser.SetModeController(ctl)
	if err := loser.SetModeWithAuditKey(ctx, "paused", "operator", "conflict-read-4284"); !errors.Is(err, ErrModeRequestConflict) {
		t.Fatalf("conflict not preserved after transient read: %v", err)
	}
	if ctl.mode != "maintenance" {
		t.Fatalf("conflict left stale runtime: %s", ctl.mode)
	}
}
