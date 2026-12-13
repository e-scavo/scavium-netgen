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

func TestMaintenance6170BackfillRequiresOptInAndExistingDatabase(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "abuse.db")
	s, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"--database", path},
		{"--database", path, "--apply"},
		{"--database", path, "--backup-confirmed"},
		{"--database", path, "--apply", "--backup-confirmed", "--page-size", "513"},
		{"--database", path, "--apply", "--backup-confirmed", "--after-id", "-1"},
		{"--database", path, "--apply", "--backup-confirmed", "--max-pages", "101"},
		{"--database", filepath.Join(t.TempDir(), "new.db"), "--apply", "--backup-confirmed"},
	} {
		if err := run(ctx, args, &bytes.Buffer{}); err == nil {
			t.Errorf("unsafe args accepted: %v", args)
		}
	}
}

func TestMaintenance6170BackfillExplicitOperationAndResume(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "legacy.db")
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
	for _, ip := range []string{"2001:0DB8:0:0:0:0:0:0066", "::ffff:198.51.100.66"} {
		if _, err = db.ExecContext(ctx, "INSERT INTO abuse_signals (kind,remote_ip,created_at) VALUES ('captcha_failed',?, '2026-12-01T10:00:00Z')", ip); err != nil {
			t.Fatal(err)
		}
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	args := []string{"--database", path, "--apply", "--backup-confirmed", "--page-size", "1", "--max-pages", "1"}
	var first bytes.Buffer
	if err = run(ctx, args, &first); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(first.String(), "scanned=1 updated=1 next-id=1 complete=false") {
		t.Fatalf("unexpected first page: %s", first.String())
	}
	var second bytes.Buffer
	if err = run(ctx, append(args, "--after-id", "1"), &second); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(second.String(), "scanned=1 updated=1 next-id=2 complete=false") {
		t.Fatalf("unexpected second page: %s", second.String())
	}
	var third bytes.Buffer
	if err = run(ctx, append(args, "--after-id", "2"), &third); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(third.String(), "scanned=0 updated=0 next-id=2 complete=true") {
		t.Fatalf("unexpected terminal page: %s", third.String())
	}
	if info, err := os.Stat(path); err != nil || info.Size() == 0 {
		t.Fatalf("DB file missing: %v", err)
	}
}
