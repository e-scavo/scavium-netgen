package admin

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"strings"
	"testing"

	storesqlite "scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

// A helper process uses a distinct Go process and SQLite connection, rather
// than a second service sharing the test process's address space.
func TestAdmin4062ModeProcessHelper(t *testing.T) {
	if os.Getenv("SCAVIUM_MODE_HELPER_4062") != "1" {
		return
	}
	path, mode := os.Getenv("SCAVIUM_MODE_DB_4062"), os.Getenv("SCAVIUM_MODE_VALUE_4062")
	db, err := storesqlite.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	svc := NewSQLiteReadAdminService(db)
	if err := svc.SetMode(context.Background(), mode, "process-operator"); err != nil {
		t.Fatal(err)
	}
	fmt.Println("MODE_COMMITTED_4062=" + mode)
}

func TestAdmin4062ModeIndependentProcessesRecoverLatest(t *testing.T) {
	path := filepath.Join(t.TempDir(), "multiprocess-mode.db")
	db, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	follower := NewSQLiteReadAdminService(db)
	for _, mode := range []string{"paused", "maintenance", "active"} {
		cmd := exec.Command(os.Args[0], "-test.run=^TestAdmin4062ModeProcessHelper$", "-test.v")
		cmd.Env = append(os.Environ(), "SCAVIUM_MODE_HELPER_4062=1", "SCAVIUM_MODE_DB_4062="+path, "SCAVIUM_MODE_VALUE_4062="+mode)
		out, err := cmd.CombinedOutput()
		if err != nil || !strings.Contains(string(out), "MODE_COMMITTED_4062="+mode) {
			t.Fatalf("process mode %s: %v\n%s", mode, err, out)
		}
		if err := follower.SyncAuditedMode(context.Background()); err != nil {
			t.Fatal(err)
		}
		if follower.fallback.mode != mode {
			t.Fatalf("follower=%s want=%s", follower.fallback.mode, mode)
		}
	}
	audits, err := db.ListAdminAudit(context.Background(), 20)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, a := range audits {
		if a.Action == "set_mode" {
			count++
		}
	}
	if count != 3 {
		t.Fatalf("mode audits=%d want 3", count)
	}
	if len(follower.fallback.auditLog.Recent(20)) != 0 {
		t.Fatal("follower must not append audits")
	}
}
