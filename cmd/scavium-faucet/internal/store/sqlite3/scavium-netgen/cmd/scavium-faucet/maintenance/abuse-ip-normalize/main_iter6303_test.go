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

// The CLI must inherit the same high-water preflight in every mode. A
// malformed sqlite_sequence row must not cause a preview or a write to
// silently reuse ID cursors after an operator alters a database.
func TestMaintenance6303CLIRejectsBrokenSequenceWithoutMutation(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "cli6303.db")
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
	original := "2001:0DB8:0:0:0:0:0:0066"
	if _, err = db.ExecContext(ctx, `INSERT INTO abuse_signals(kind,remote_ip,created_at) VALUES('captcha_failed',?,'2026-01-01T00:00:00Z')`, original); err != nil {
		t.Fatal(err)
	}
	if err = run(ctx, []string{"--database", path, "--verify-only"}, &bytes.Buffer{}); err != nil {
		t.Fatalf("valid preflight: %v", err)
	}
	if _, err = db.ExecContext(ctx, `UPDATE sqlite_sequence SET seq=0 WHERE name='abuse_signals'`); err != nil {
		t.Fatal(err)
	}
	for _, flags := range [][]string{
		{"--verify-only"},
		{"--preview"},
		{"--apply", "--backup-confirmed"},
	} {
		args := append([]string{"--database", path}, flags...)
		if err = run(ctx, args, &bytes.Buffer{}); err == nil {
			t.Errorf("invalid high-water accepted for %v", flags)
		}
		var current string
		if err = db.QueryRowContext(ctx, `SELECT remote_ip FROM abuse_signals WHERE id=1`).Scan(&current); err != nil {
			t.Fatal(err)
		}
		if current != original {
			t.Fatalf("mode %v modified evidence: %q", flags, current)
		}
	}
}
