package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	_ "modernc.org/sqlite"
	"scavium-netgen/cmd/scavium-faucet/migrations"
)

func source6330(t *testing.T, wal bool) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "legacy.sqlite")
	db, err := sql.Open("sqlite", "file:"+p)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if wal {
		if _, err = db.Exec("PRAGMA journal_mode=WAL"); err != nil {
			t.Fatal(err)
		}
	}
	base, err := migrations.FS.ReadFile("001_initial.sql")
	if err != nil { // select embedded 001 without assuming a filename
		entries, e := migrations.FS.ReadDir(".")
		if e != nil {
			t.Fatal(e)
		}
		for _, x := range entries {
			if strings.HasPrefix(x.Name(), "001_") {
				base, err = migrations.FS.ReadFile(x.Name())
				break
			}
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	if _, err = db.Exec(string(base)); err != nil {
		t.Fatalf("initial fixture: %v", err)
	}
	if _, err = db.Exec(`CREATE TABLE schema_migrations (name TEXT PRIMARY KEY, applied_at TEXT NOT NULL)`); err != nil {
		t.Fatal(err)
	}
	entries, err := migrations.FS.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range entries {
		if strings.HasPrefix(x.Name(), "001_") {
			if _, err = db.Exec(`INSERT INTO schema_migrations(name,applied_at) VALUES (?,?)`, x.Name(), "2026-01-01T00:00:00Z"); err != nil {
				t.Fatal(err)
			}
			break
		}
	}
	if _, err = db.Exec(`INSERT INTO requests(id,address,amount_wei,status,reason,created_at,updated_at) VALUES ('claim-6330','0x0000000000000000000000000000000000000001','7','queued','','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestUpgradeRehearsalMigrationAndRestore6330(t *testing.T) {
	src := source6330(t, true)
	dest := filepath.Join(t.TempDir(), "bundle")
	var output bytes.Buffer
	if err := run(context.Background(), []string{"--database", src, "--output-dir", dest}, &output); err != nil {
		t.Fatalf("rehearsal: %v", err)
	}
	for _, name := range []string{"pre-upgrade.sqlite", "upgraded.sqlite", "restore-verified.sqlite", "report.json"} {
		if _, err := os.Stat(filepath.Join(dest, name)); err != nil {
			t.Fatalf("missing %s: %v", name, err)
		}
	}
	original, err := sql.Open("sqlite", "file:"+src+"?mode=ro")
	if err != nil {
		t.Fatal(err)
	}
	defer original.Close()
	upgraded, err := sql.Open("sqlite", "file:"+filepath.Join(dest, "upgraded.sqlite")+"?mode=ro")
	if err != nil {
		t.Fatal(err)
	}
	defer upgraded.Close()
	for _, db := range []*sql.DB{original, upgraded} {
		var n int
		if err := db.QueryRow("SELECT count(*) FROM requests WHERE id='claim-6330'").Scan(&n); err != nil || n != 1 {
			t.Fatalf("claim not preserved: %v %d", err, n)
		}
	}
	var before, after int
	if err := original.QueryRow("SELECT count(*) FROM schema_migrations").Scan(&before); err != nil {
		t.Fatal(err)
	}
	if err := upgraded.QueryRow("SELECT count(*) FROM schema_migrations").Scan(&after); err != nil {
		t.Fatal(err)
	}
	if before != 1 || after < 100 {
		t.Fatalf("expected legacy to current migration upgrade: %d -> %d", before, after)
	}
	bb, err := os.ReadFile(filepath.Join(dest, "report.json"))
	if err != nil {
		t.Fatal(err)
	}
	var report map[string]interface{}
	if err = json.Unmarshal(bb, &report); err != nil {
		t.Fatal(err)
	}
	if report["status"] != "passed" {
		t.Fatalf("report: %v", report)
	}
}

func TestUpgradeRehearsalRejectsUnsafeInput6330(t *testing.T) {
	good := source6330(t, false)
	cases := []struct{ name, db string }{{"missing", filepath.Join(t.TempDir(), "missing.sqlite")}, {"empty", filepath.Join(t.TempDir(), "empty.sqlite")}, {"directory", t.TempDir()}}
	if err := os.WriteFile(cases[1].db, nil, 0600); err != nil {
		t.Fatal(err)
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			dest := filepath.Join(t.TempDir(), "result")
			err := run(context.Background(), []string{"--database", tt.db, "--output-dir", dest}, &bytes.Buffer{})
			if err == nil {
				t.Fatal("accepted unsafe database")
			}
			if _, e := os.Stat(dest); !os.IsNotExist(e) {
				t.Fatalf("left misleading output after failure: %v", e)
			}
		})
	}
	t.Run("existing-output", func(t *testing.T) {
		dest := t.TempDir()
		sentinel := filepath.Join(dest, "keep")
		_ = os.WriteFile(sentinel, []byte("keep"), 0600)
		if err := run(context.Background(), []string{"--database", good, "--output-dir", dest}, &bytes.Buffer{}); err == nil {
			t.Fatal("overwrote destination")
		}
		if b, _ := os.ReadFile(sentinel); string(b) != "keep" {
			t.Fatal("changed destination")
		}
	})
	t.Run("canceled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		dest := filepath.Join(t.TempDir(), "out")
		if err := run(ctx, []string{"--database", good, "--output-dir", dest}, &bytes.Buffer{}); err == nil {
			t.Fatal("ignored cancellation")
		}
		if _, e := os.Stat(dest); !os.IsNotExist(e) {
			t.Fatal("created output despite cancellation")
		}
	})
}
