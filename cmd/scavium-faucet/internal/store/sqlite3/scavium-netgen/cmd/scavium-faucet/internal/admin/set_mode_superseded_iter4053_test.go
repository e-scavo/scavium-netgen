package admin

import (
	"context"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	storesqlite "scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

type supersedingModeStore4053 struct {
	*storesqlite.Store
	superseded bool
}

func (s *supersedingModeStore4053) AppendFaucetModeIfVersion(ctx context.Context, version int64, entry domain.AdminAuditEntry) (bool, error) {
	ok, err := s.Store.AppendFaucetModeIfVersion(ctx, version, entry)
	if err != nil || !ok {
		return ok, err
	}
	next, err := s.Store.LatestAuditedFaucetModeVersion(ctx)
	if err != nil {
		return false, err
	}
	other := domain.AdminAuditEntry{Action: "set_mode", Actor: "other-instance", Target: "faucet", Detail: "maintenance", CreatedAt: time.Now().UTC().Format(time.RFC3339Nano)}
	s.superseded, err = s.Store.AppendFaucetModeIfVersion(ctx, next, other)
	return ok, err
}
func TestAdmin4053SupersededModeIsNotPublished(t *testing.T) {
	db, err := testfixture.Open(t, filepath.Join(t.TempDir(), "mode.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	wrapped := &supersedingModeStore4053{Store: db}
	svc := NewSQLiteReadAdminService(wrapped)
	if err := svc.SetMode(context.Background(), "paused", "operator"); err != nil {
		t.Fatal(err)
	}
	if !wrapped.superseded {
		t.Fatal("interleaving did not happen")
	}
	got, err := svc.Dashboard(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got.Mode != "maintenance" {
		t.Fatalf("stale publication: %s", got.Mode)
	}
	entries, err := db.ListAdminAudit(context.Background(), 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 {
		t.Fatalf("audit count=%d", len(entries))
	}
}
