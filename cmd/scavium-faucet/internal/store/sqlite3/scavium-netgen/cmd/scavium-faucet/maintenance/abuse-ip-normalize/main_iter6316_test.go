package main

import (
	"bytes"
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"

	_ "modernc.org/sqlite"
)

// A nonpositive ID is invisible to the CLI's cursor range starting at zero.
// Every exposed maintenance mode must refuse to certify this historical DB,
// and even the explicit writer must leave its evidence unchanged.
func TestMaintenance6316CLIRejectsUnreachableIDsWithoutMutation(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "negative-cli.db")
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
	defer db.Close()
	const original = "2001:0DB8:0:0:0:0:0:0044"
	if _, err = db.ExecContext(ctx, `INSERT INTO abuse_signals(id,kind,remote_ip,created_at) VALUES (-5,'captcha_failed',?,'2026-01-01T00:00:00Z')`, original); err != nil {
		t.Fatal(err)
	}
	if _, err = db.ExecContext(ctx, `INSERT INTO abuse_signals(kind,remote_ip,created_at) VALUES ('captcha_failed',?,'2026-01-01T00:00:00Z')`, original); err != nil {
		t.Fatal(err)
	}
	for _, flags := range [][]string{
		{"--verify-only"},
		{"--preview"},
		{"--check-normalized", "--through-id", "100"},
		{"--apply", "--backup-confirmed", "--through-id", "100"},
	} {
		args := append([]string{"--database", path}, flags...)
		if err := run(ctx, args, &bytes.Buffer{}); err == nil {
			t.Errorf("mode %v incorrectly accepted skipped IP evidence", flags)
		}
		var first, second string
		if err := db.QueryRowContext(ctx, `SELECT remote_ip FROM abuse_signals WHERE id=-5`).Scan(&first); err != nil {
			t.Fatal(err)
		}
		if err := db.QueryRowContext(ctx, `SELECT remote_ip FROM abuse_signals WHERE id>0 LIMIT 1`).Scan(&second); err != nil {
			t.Fatal(err)
		}
		if first != original || second != original {
			t.Fatalf("mode %v modified evidence: %q, %q", flags, first, second)
		}
	}
}
