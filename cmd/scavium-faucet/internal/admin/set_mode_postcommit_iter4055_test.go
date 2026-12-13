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

type modePostcommit4055 struct {
	*storesqlite.Store
	failReads int
	reads     int
}

func (s *modePostcommit4055) LatestAuditedFaucetMode(ctx context.Context) (string, bool, error) {
	s.reads++
	if s.failReads > 0 {
		s.failReads--
		return "", false, errors.New("injected postcommit read")
	}
	return s.Store.LatestAuditedFaucetMode(ctx)
}
func TestAdmin4055TransientPostcommitReadDoesNotDuplicateAudit(t *testing.T) {
	db, err := testfixture.Open(t, filepath.Join(t.TempDir(), "mode.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	wrapped := &modePostcommit4055{Store: db, failReads: 1}
	svc := NewSQLiteReadAdminService(wrapped)
	if err := svc.SetMode(context.Background(), "paused", "operator"); err != nil {
		t.Fatal(err)
	}
	if wrapped.reads != 2 || svc.fallback.mode != "paused" {
		t.Fatalf("reads=%d mode=%s", wrapped.reads, svc.fallback.mode)
	}
	audits, err := db.ListAdminAudit(context.Background(), 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(audits) != 1 {
		t.Fatalf("durable audits=%d", len(audits))
	}
}
func TestAdmin4056PersistentPostcommitReadRecoversWithoutSecondWrite(t *testing.T) {
	db, err := testfixture.Open(t, filepath.Join(t.TempDir(), "mode.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	wrapped := &modePostcommit4055{Store: db, failReads: 2}
	svc := NewSQLiteReadAdminService(wrapped)
	err = svc.SetMode(context.Background(), "maintenance", "operator")
	if err == nil || !strings.Contains(err.Error(), "mode committed; reconciliation required") {
		t.Fatalf("unexpected error: %v", err)
	}
	if svc.fallback.mode != "active" {
		t.Fatalf("premature publication: %s", svc.fallback.mode)
	}
	audits, err := db.ListAdminAudit(context.Background(), 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(audits) != 1 {
		t.Fatalf("durable audits=%d", len(audits))
	}
	if err := svc.SyncAuditedMode(context.Background()); err != nil {
		t.Fatal(err)
	}
	if svc.fallback.mode != "maintenance" {
		t.Fatalf("reconciled mode=%s", svc.fallback.mode)
	}
	audits, err = db.ListAdminAudit(context.Background(), 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(audits) != 1 {
		t.Fatalf("duplicate audit: %d", len(audits))
	}
}
