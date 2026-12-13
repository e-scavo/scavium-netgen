package main

import (
	"bytes"
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"

	_ "modernc.org/sqlite"
)

func TestMaintenance6183VerifyOnlyOnHealthyAndDamagedDatabase(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "verify.db")
	s, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	args := []string{"--database", path, "--verify-only"}
	var output bytes.Buffer
	if err = run(ctx, args, &output); err != nil {
		t.Fatalf("valid DB read-only verification failed: %v", err)
	}
	if !strings.Contains(output.String(), "verified=") {
		t.Fatalf("no verification result: %q", output.String())
	}
	if err = run(ctx, append(args, "--apply"), &bytes.Buffer{}); err == nil {
		t.Fatal("verify-only must be mutually exclusive with apply")
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.ExecContext(ctx, "DELETE FROM schema_migrations WHERE name='101_journaled_claim_identity_immutable.sql'")
	if err != nil {
		t.Fatal(err)
	}
	db.Close()
	if err = run(ctx, args, &bytes.Buffer{}); err == nil {
		t.Fatal("verify-only accepted incomplete migration history")
	}
	db, err = sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var n int
	if err = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM schema_migrations WHERE name='101_journaled_claim_identity_immutable.sql'").Scan(&n); err != nil || n != 0 {
		t.Fatalf("verification mutated schema count=%d err=%v", n, err)
	}
}

func TestMaintenance6183VerifyOnlyRejectsUninitializedWithoutCreatingSchema(t *testing.T) {
	path := filepath.Join(t.TempDir(), "empty.db")
	if err := os.WriteFile(path, []byte{}, 0600); err != nil {
		t.Fatal(err)
	}
	if err := run(context.Background(), []string{"--database", path, "--verify-only"}, &bytes.Buffer{}); err == nil {
		t.Fatal("verify-only accepted uninitialized DB")
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Size() != 0 {
		t.Fatalf("verify-only created schema: size=%d", info.Size())
	}
}
