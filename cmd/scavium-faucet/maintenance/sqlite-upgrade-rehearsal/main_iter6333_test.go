package main

import (
	"bytes"
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUpgradeBundleIndependentVerifier6333(t *testing.T) {
	src := source6330(t, false)
	dest := filepath.Join(t.TempDir(), "bundle")
	if err := run(context.Background(), []string{"--database", src, "--output-dir", dest}, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	if err := run(context.Background(), []string{"--verify-bundle", dest}, &output); err != nil {
		t.Fatalf("valid saved bundle rejected: %v", err)
	}
	if !strings.Contains(output.String(), "PASS") {
		t.Fatalf("missing verification result: %s", output.String())
	}
	for _, name := range []string{"pre-upgrade.sqlite", "upgraded.sqlite", "restore-verified.sqlite", "report.json"} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(dest, name)
			original, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			defer os.WriteFile(path, original, 0600)
			if err := os.WriteFile(path, append(original, []byte("TAMPER")...), 0600); err != nil {
				t.Fatal(err)
			}
			var out bytes.Buffer
			err = run(context.Background(), []string{"--verify-bundle", dest}, &out)
			if err == nil {
				t.Fatalf("accepted modified %s", name)
			}
		})
	}
}

func TestUpgradeRehearsalUnknownMigrationRejected6333(t *testing.T) {
	src := source6330(t, false)
	// The first legacy fixture leaves a normal SQLite file with an inventory.
	db, err := openReadonly6330(src)
	if err != nil {
		t.Fatal(err)
	}
	_ = db.Close()
	// Use a writable connection to introduce a future marker, not to change schema.
	d, err := openForFixture6333(src)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = d.Exec(`INSERT INTO schema_migrations(name,applied_at) VALUES ('999_future.sql','2026-01-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	_ = d.Close()
	dest := filepath.Join(t.TempDir(), "bundle")
	err = run(context.Background(), []string{"--database", src, "--output-dir", dest}, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "unknown migration") {
		t.Fatalf("accepted future schema: %v", err)
	}
	if _, err = os.Stat(dest); !os.IsNotExist(err) {
		t.Fatalf("left misleading output: %v", err)
	}
}

func openForFixture6333(path string) (*sql.DB, error) { return sql.Open("sqlite", "file:"+path) }
