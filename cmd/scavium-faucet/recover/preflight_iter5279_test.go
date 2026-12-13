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
)

func TestRecovery5279RejectsUnrelatedSQLiteBeforeRPC(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "unrelated.sqlite")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec("CREATE TABLE unrelated (id INTEGER PRIMARY KEY)"); err != nil {
		t.Fatal(err)
	}
	db.Close()
	var out bytes.Buffer
	err = runRecovery5268(context.Background(), validArgs5269(path, "http://127.0.0.1:1"), &out)
	if err == nil || !strings.Contains(err.Error(), "schema missing") {
		t.Fatalf("unexpected result %v", err)
	}
	if out.Len() != 0 {
		t.Fatal("success message on rejected database")
	}
	db, err = sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var n int
	if err = db.QueryRow("SELECT count(*) FROM sqlite_master WHERE name='schema_migrations'").Scan(&n); err != nil || n != 0 {
		t.Fatalf("unexpected migration %d %v", n, err)
	}
}
func TestRecovery5280RejectsParentSymlinkAndNonSQLite(t *testing.T) {
	root := t.TempDir()
	real := filepath.Join(root, "real")
	if err := os.Mkdir(real, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(real, "faucet.sqlite")
	s, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	s.Close()
	alias := filepath.Join(root, "alias")
	if err := os.Symlink(real, alias); err != nil {
		t.Skip(err)
	}
	if err := verifyRecoveryDatabase5279(context.Background(), filepath.Join(alias, "faucet.sqlite")); err == nil || !strings.Contains(err.Error(), "symbolic link") {
		t.Fatalf("parent alias accepted: %v", err)
	}
	if err := verifyRecoveryDatabase5279(context.Background(), path); err != nil {
		t.Fatalf("real SQLite rejected: %v", err)
	}
	arbitrary := filepath.Join(root, "arbitrary.sqlite")
	if err := os.WriteFile(arbitrary, []byte("not sqlite"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := verifyRecoveryDatabase5279(context.Background(), arbitrary); err == nil || !strings.Contains(err.Error(), "header") && !strings.Contains(err.Error(), "SQLite database") {
		t.Fatalf("arbitrary file accepted: %v", err)
	}
}

func TestRecovery5281RejectsHomonymousIncompatibleTables(t *testing.T) {
	path := filepath.Join(t.TempDir(), "fake-faucet.sqlite")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	for _, query := range []string{"CREATE TABLE requests (id TEXT PRIMARY KEY)", "CREATE TABLE signed_transaction_attempts (claim_id TEXT PRIMARY KEY)"} {
		if _, err := db.Exec(query); err != nil {
			t.Fatal(err)
		}
	}
	db.Close()
	err = verifyRecoveryDatabase5279(context.Background(), path)
	if err == nil || !strings.Contains(err.Error(), "missing required column") {
		t.Fatalf("fake layout passed preflight: %v", err)
	}
	db, err = sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var n int
	if err := db.QueryRow("SELECT count(*) FROM sqlite_master WHERE name='schema_migrations'").Scan(&n); err != nil || n != 0 {
		t.Fatalf("migrated unrelated database %d: %v", n, err)
	}
}
