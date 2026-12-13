package app

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	storesqlite "scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

func TestApp4045ModeSyncAcrossActiveInstances(t *testing.T) {
	db, err := storesqlite.Open(filepath.Join(t.TempDir(), "mode-sync.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	writer := admin.NewSQLiteReadAdminService(db)
	follower := admin.NewSQLiteReadAdminService(db)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- runAuditedModeSync4045(ctx, follower, 5*time.Millisecond) }()
	for _, mode := range []string{"paused", "maintenance", "active"} {
		if err := writer.SetMode(context.Background(), mode, "operator"); err != nil {
			t.Fatal(err)
		}
		deadline := time.After(2 * time.Second)
		for {
			dashboard, err := follower.Dashboard(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			if dashboard.Mode == mode {
				break
			}
			select {
			case <-deadline:
				t.Fatalf("mode %s not synchronized", mode)
			case <-time.After(5 * time.Millisecond):
			}
		}
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("sync shutdown: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("sync did not stop")
	}
}
