package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/migrations"
)

// A real historical cut at migration 068, rather than only an all-new DB:
// the rehearsal must cross the actual 069..latest embedded upgrade boundary.
func TestUpgradeRehearsalBoundary068To1016335(t *testing.T) {
	source := filepath.Join(t.TempDir(), "legacy068.sqlite")
	db, err := sql.Open("sqlite", "file:"+source)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(`CREATE TABLE schema_migrations (name TEXT PRIMARY KEY, applied_at TEXT NOT NULL)`); err != nil {
		t.Fatal(err)
	}
	entries, err := migrations.FS.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, 0)
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") && e.Name() < "069_" {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	for _, name := range names {
		raw, err := migrations.FS.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = db.Exec(string(raw)); err != nil {
			t.Fatalf("legacy migration %s: %v", name, err)
		}
		if _, err = db.Exec(`INSERT INTO schema_migrations(name,applied_at) VALUES (?,?)`, name, "2026-01-01T00:00:00Z"); err != nil {
			t.Fatal(err)
		}
	}
	_ = db.Close()
	if len(names) != 68 {
		t.Fatalf("expected 68 historic migrations, got %d", len(names))
	}
	dest := filepath.Join(t.TempDir(), "verified")
	if err = run(context.Background(), []string{"--database", source, "--output-dir", dest}, &bytes.Buffer{}); err != nil {
		t.Fatalf("068->101: %v", err)
	}
	data, err := os.ReadFile(filepath.Join(dest, "report.json"))
	if err != nil {
		t.Fatal(err)
	}
	var r Report
	if err = json.Unmarshal(data, &r); err != nil {
		t.Fatal(err)
	}
	known, err := migrationNames6330()
	if err != nil {
		t.Fatal(err)
	}
	if r.BeforeMigrations != 68 || r.AfterMigrations != len(known) || r.ExpectedMigrations != len(known) {
		t.Fatalf("wrong 069->latest migration proof: %+v", r)
	}
}
