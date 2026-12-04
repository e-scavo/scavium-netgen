package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestUpgradeRehearsalLiteralSpecialPaths6336(t *testing.T) {
	// The ordinary Store.Open path can interpret '?' as a DSN query delimiter.
	// A rehearsal destination is a literal filesystem name, not a URI.
	src := source6330(t, false)
	parent := filepath.Join(t.TempDir(), "literal?dir#percent%")
	if err := os.Mkdir(parent, 0700); err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(parent, "run?1#%")
	if err := run(context.Background(), []string{"--database", src, "--output-dir", dest}, &bytes.Buffer{}); err != nil {
		t.Fatalf("special output path: %v", err)
	}
	if err := run(context.Background(), []string{"--verify-bundle", dest}, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
}

func TestUpgradeRehearsalFailedMigrationNeverPublishes6336(t *testing.T) {
	src := source6330(t, false)
	db, err := openForFixture6333(src)
	if err != nil {
		t.Fatal(err)
	}
	// Squat on the exact name of a future critical guard with an inert body.
	_, err = db.Exec(`CREATE TRIGGER trg_signed_journal_versioned_no_replace_096 BEFORE INSERT ON requests BEGIN SELECT 1; END`)
	if err != nil {
		t.Fatal(err)
	}
	_ = db.Close()
	dest := filepath.Join(t.TempDir(), "failed-run")
	if err := run(context.Background(), []string{"--database", src, "--output-dir", dest}, &bytes.Buffer{}); err == nil {
		t.Fatal("accepted fraudulent embedded migration guard")
	}
	if _, err := os.Stat(dest); !os.IsNotExist(err) {
		t.Fatalf("failed rehearsal published bundle: %v", err)
	}
	db, err = openReadonly6330(src)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var count int
	if err := db.QueryRow(`SELECT count(*) FROM schema_migrations`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("source was migrated: count %d err %v", count, err)
	}
}
