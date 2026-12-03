package admin

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	storesqlite "scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

// The child stops after the SQLite CAS commits but before the runtime mode is published.
type modeCrash4065 struct {
	*storesqlite.Store
	marker string
}

func (s *modeCrash4065) LatestAuditedFaucetMode(ctx context.Context) (string, bool, error) {
	if err := os.WriteFile(s.marker, []byte("committed"), 0600); err != nil {
		return "", false, err
	}
	select {} // parent terminates this process; never publish the local mode
}
func TestAdmin4065CrashChild(t *testing.T) {
	if os.Getenv("SCAVIUM_MODE_CRASH_4065") != "1" {
		return
	}
	db, err := storesqlite.Open(os.Getenv("SCAVIUM_MODE_DB_4065"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	svc := NewSQLiteReadAdminService(&modeCrash4065{Store: db, marker: os.Getenv("SCAVIUM_MODE_MARKER_4065")})
	if err := svc.SetMode(context.Background(), "maintenance", "crash-operator"); err != nil {
		t.Fatal(err)
	}
	t.Fatal("unexpected publication after simulated crash point")
}
func TestAdmin4065CrashAfterCommitRecoversWithoutDuplicate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mode.db")
	marker := filepath.Join(t.TempDir(), "committed")
	cmd := exec.Command(os.Args[0], "-test.run=^TestAdmin4065CrashChild$")
	// The child may be running 100+ schema upgrades under concurrent test load.
	// Capture any startup failure rather than reporting only a missing marker.
	startupLog, logErr := os.CreateTemp(t.TempDir(), "subprocess-*.log")
	if logErr != nil {
		t.Fatal(logErr)
	}
	defer startupLog.Close()
	cmd.Stdout, cmd.Stderr = startupLog, startupLog
	cmd.Env = append(os.Environ(), "SCAVIUM_MODE_CRASH_4065=1", "SCAVIUM_MODE_DB_4065="+path, "SCAVIUM_MODE_MARKER_4065="+marker)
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
			t.Fatalf("child did not reach committed CAS: child output: %s", output)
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
	if svc.fallback.mode != "maintenance" {
		t.Fatalf("recovered mode %q", svc.fallback.mode)
	}
	audits, err := db.ListAdminAudit(context.Background(), 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(audits) != 1 || audits[0].Detail != "maintenance" || !strings.EqualFold(audits[0].Action, "set_mode") {
		t.Fatalf("unexpected audits: %+v", audits)
	}
	if err := svc.SyncAuditedMode(context.Background()); err != nil {
		t.Fatal(err)
	}
	audits, err = db.ListAdminAudit(context.Background(), 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(audits) != 1 {
		t.Fatalf("recovery duplicated audit: %d", len(audits))
	}
}
