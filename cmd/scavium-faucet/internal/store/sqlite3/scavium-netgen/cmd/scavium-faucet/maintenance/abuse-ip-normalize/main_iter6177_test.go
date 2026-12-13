package main

import (
	"bytes"
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"

	_ "modernc.org/sqlite"
)

// A maintenance command must not upgrade databases as a side effect of
// inspecting them: upgrades need a separate, deliberate operational plan.
func TestMaintenance6177RefusesIncompleteMigrationWithoutRepair(t *testing.T) {
	path := filepath.Join(t.TempDir(), "incomplete.db")
	s, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`DELETE FROM schema_migrations WHERE name='101_journaled_claim_identity_immutable.sql'`)
	if err != nil {
		t.Fatal(err)
	}
	db.Close()
	err = run(context.Background(), []string{"--database", path, "--apply", "--backup-confirmed"}, &bytes.Buffer{})
	if err == nil {
		t.Fatal("maintenance silently replayed missing schema migration")
	}
	db, err = sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var n int
	if err = db.QueryRow(`SELECT COUNT(*) FROM schema_migrations WHERE name='101_journaled_claim_identity_immutable.sql'`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("maintenance changed migration history n=%d err=%v", n, err)
	}
}

func TestMaintenance6177RefusesEmptyExistingFileWithoutInitializingSchema(t *testing.T) {
	path := filepath.Join(t.TempDir(), "uninitialized.db")
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
	err := run(context.Background(), []string{"--database", path, "--apply", "--backup-confirmed"}, &bytes.Buffer{})
	if err == nil {
		t.Fatal("maintenance initialized an empty file instead of rejecting an uninitialized DB")
	}
	info, err := os.Stat(path)
	if err != nil || info.Size() != 0 {
		t.Fatalf("uninitialized DB was modified size=%v err=%v", info.Size(), err)
	}
}
