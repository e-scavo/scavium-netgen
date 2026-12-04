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

func TestPX1ExactHistoricalMigrationPrefix6466(t *testing.T) {
	ctx := context.Background()
	source := source6330(t, false) // intentionally starts from canonical 001
	correct := filepath.Join(t.TempDir(), "bundle-pass")
	if err := run(ctx, []string{"--database", source, "--output-dir", correct, "--expect-before-migrations", "1"}, &bytes.Buffer{}); err != nil {
		t.Fatalf("valid exact migration prefix: %v", err)
	}
	if err := run(ctx, []string{"--verify-bundle", correct, "--expect-before-migrations", "1"}, &bytes.Buffer{}); err != nil {
		t.Fatalf("independent bundle verification: %v", err)
	}
	if err := run(ctx, []string{"--verify-bundle", correct, "--expect-before-migrations", "68"}, &bytes.Buffer{}); err == nil {
		t.Fatal("wrong legacy snapshot accepted")
	}
	mismatch := filepath.Join(t.TempDir(), "bundle-wrong-version")
	if err := run(ctx, []string{"--database", source, "--output-dir", mismatch, "--expect-before-migrations", "68"}, &bytes.Buffer{}); err == nil {
		t.Fatal("wrong historical migration version accepted")
	}
	if _, err := os.Stat(mismatch); !os.IsNotExist(err) {
		t.Fatalf("left misleading acceptance bundle: %v", err)
	}
	db, err := sql.Open("sqlite", "file:"+source)
	if err != nil {
		t.Fatal(err)
	}
	// A nonconsecutive marker cannot masquerade as an exact prefix of length two.
	if _, err = db.Exec("INSERT INTO schema_migrations(name,applied_at) VALUES ('003_abuse_signals.sql','2026-01-01T00:00:00Z')"); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	malformed := filepath.Join(t.TempDir(), "bundle-gap")
	err = run(ctx, []string{"--database", source, "--output-dir", malformed, "--expect-before-migrations", "2"}, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "outside required") {
		t.Fatalf("gap in expected historical migrations accepted: %v", err)
	}
	if _, err := os.Stat(malformed); !os.IsNotExist(err) {
		t.Fatalf("left bad acceptance bundle: %v", err)
	}
}
