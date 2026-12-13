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
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	storesqlite "scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

func TestAdmin4063CASProcessHelper(t *testing.T) {
	if os.Getenv("SCAVIUM_CAS_HELPER_4063") != "1" {
		return
	}
	path, mode, dir := os.Getenv("SCAVIUM_CAS_DB_4063"), os.Getenv("SCAVIUM_CAS_MODE_4063"), os.Getenv("SCAVIUM_CAS_BARRIER_4063")
	db, err := storesqlite.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	version, err := db.LatestAuditedFaucetModeVersion(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, mode+".ready"), []byte("ready"), 0600); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(10 * time.Second)
	for {
		if _, err := os.Stat(filepath.Join(dir, "start")); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("barrier timeout")
		}
		time.Sleep(10 * time.Millisecond)
	}
	entry := domain.AdminAuditEntry{Action: "set_mode", Actor: "cas-process", Target: "faucet", Detail: mode, CreatedAt: time.Now().UTC().Format(time.RFC3339Nano)}
	ok, err := db.AppendFaucetModeIfVersion(context.Background(), version, entry)
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		fmt.Println("CAS_4063=WIN")
	} else {
		fmt.Println("CAS_4063=STALE")
	}
}

func TestAdmin4063CASIndependentProcessesSingleWinner(t *testing.T) {
	path, dir := filepath.Join(t.TempDir(), "cas.db"), t.TempDir()
	db, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	type result struct {
		out string
		err error
	}
	results := make(chan result, 2)
	for _, mode := range []string{"paused", "maintenance"} {
		cmd := exec.Command(os.Args[0], "-test.run=^TestAdmin4063CASProcessHelper$", "-test.v")
		cmd.Env = append(os.Environ(), "SCAVIUM_CAS_HELPER_4063=1", "SCAVIUM_CAS_DB_4063="+path, "SCAVIUM_CAS_MODE_4063="+mode, "SCAVIUM_CAS_BARRIER_4063="+dir)
		go func() { out, err := cmd.CombinedOutput(); results <- result{string(out), err} }()
	}
	deadline := time.Now().Add(10 * time.Second)
	for {
		_, a := os.Stat(filepath.Join(dir, "paused.ready"))
		_, b := os.Stat(filepath.Join(dir, "maintenance.ready"))
		if a == nil && b == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("processes did not reach CAS barrier")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err := os.WriteFile(filepath.Join(dir, "start"), []byte("go"), 0600); err != nil {
		t.Fatal(err)
	}
	wins, stale := 0, 0
	for i := 0; i < 2; i++ {
		r := <-results
		if r.err != nil {
			t.Fatalf("CAS child: %v\n%s", r.err, r.out)
		}
		if strings.Contains(r.out, "CAS_4063=WIN") {
			wins++
		}
		if strings.Contains(r.out, "CAS_4063=STALE") {
			stale++
		}
	}
	if wins != 1 || stale != 1 {
		t.Fatalf("wins=%d stale=%d", wins, stale)
	}
	audits, err := db.ListAdminAudit(context.Background(), 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(audits) != 1 || audits[0].Action != "set_mode" {
		t.Fatalf("audits=%+v", audits)
	}
}
