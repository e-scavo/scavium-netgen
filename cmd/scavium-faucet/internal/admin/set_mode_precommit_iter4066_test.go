package admin

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	storesqlite "scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

type modePrecommit4066 struct {
	*storesqlite.Store
	marker string
}

func (s *modePrecommit4066) AppendFaucetModeIfVersion(ctx context.Context, version int64, entry domain.AdminAuditEntry) (bool, error) {
	if err := os.WriteFile(s.marker, []byte("before-commit"), 0600); err != nil {
		return false, err
	}
	select {} // stop before invoking the durable CAS
}
func TestAdmin4066PrecommitChild(t *testing.T) {
	if os.Getenv("SCAVIUM_MODE_PRECOMMIT_4066") != "1" {
		return
	}
	db, err := storesqlite.Open(os.Getenv("SCAVIUM_MODE_DB_4066"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	svc := NewSQLiteReadAdminService(&modePrecommit4066{Store: db, marker: os.Getenv("SCAVIUM_MODE_MARKER_4066")})
	if err := svc.SetMode(context.Background(), "paused", "crash-operator"); err != nil {
		t.Fatal(err)
	}
	t.Fatal("unexpected completion")
}
func TestAdmin4066CrashBeforeCommitDoesNotPublishOrAudit(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mode.db")
	marker := filepath.Join(t.TempDir(), "before")
	cmd := exec.Command(os.Args[0], "-test.run=^TestAdmin4066PrecommitChild$")
	// The child may be running 100+ schema upgrades under concurrent test load.
	// Capture any startup failure rather than reporting only a missing marker.
	startupLog, logErr := os.CreateTemp(t.TempDir(), "subprocess-*.log")
	if logErr != nil {
		t.Fatal(logErr)
	}
	defer startupLog.Close()
	cmd.Stdout, cmd.Stderr = startupLog, startupLog
	cmd.Env = append(os.Environ(), "SCAVIUM_MODE_PRECOMMIT_4066=1", "SCAVIUM_MODE_DB_4066="+path, "SCAVIUM_MODE_MARKER_4066="+marker)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cmd.Process.Kill(); _, _ = cmd.Process.Wait() }()
	deadline := time.Now().Add(45 * time.Second)
	for {
		if _, err := os.Stat(marker); err == nil {
			break
		}
		if time.Now().After(deadline) {
			output, _ := os.ReadFile(startupLog.Name())
			t.Fatalf("child did not reach precommit: child output: %s", output)
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_, _ = cmd.Process.Wait()
	db, err := storesqlite.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	svc := NewSQLiteReadAdminService(db)
	if err := svc.SyncAuditedMode(context.Background()); err != nil {
		t.Fatal(err)
	}
	if svc.fallback.mode != "active" {
		t.Fatalf("uncommitted mode published: %s", svc.fallback.mode)
	}
	audits, err := db.ListAdminAudit(context.Background(), 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(audits) != 0 {
		t.Fatalf("uncommitted audit: %+v", audits)
	}
}
