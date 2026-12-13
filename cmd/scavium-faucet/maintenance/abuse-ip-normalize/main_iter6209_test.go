package main

import (
	"bytes"
	"context"
	"database/sql"
	"path/filepath"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
)

func TestMaintenance6209ResumePreviewPreservesPreviousHighWater(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "resumed.db")
	s, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	insert := func(ip string) {
		t.Helper()
		if _, err := db.ExecContext(ctx, `INSERT INTO abuse_signals (kind,remote_ip,created_at) VALUES ('captcha_failed',?,'2026-12-01T00:00:00Z')`, ip); err != nil {
			t.Fatal(err)
		}
	}
	insert("::ffff:192.0.2.1")
	insert("::ffff:192.0.2.2")
	insert("::ffff:192.0.2.3")
	var first bytes.Buffer
	if err := run(ctx, []string{"--database", path, "--preview", "--page-size", "1", "--max-pages", "1"}, &first); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(first.String(), "through-id=3") || !strings.Contains(first.String(), "next-id=1") {
		t.Fatalf("first preview not checkpointable: %s", first.String())
	}
	insert("::ffff:192.0.2.4")
	var second bytes.Buffer
	if err := run(ctx, []string{"--database", path, "--preview", "--after-id", "1", "--through-id", "3", "--page-size", "1", "--max-pages", "4"}, &second); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(second.String(), "preview-total-scanned=2 ") || !strings.Contains(second.String(), "complete=true through-id=3") {
		t.Fatalf("resumed preview crossed high-water: %s", second.String())
	}
	for _, args := range [][]string{
		{"--database", path, "--verify-only", "--through-id", "3"},
		// Since 6217, bounded apply is explicitly permitted only with both
		// write authorization flags; the missing backup confirmation is unsafe.
		{"--database", path, "--apply", "--through-id", "3"},
		{"--database", path, "--preview", "--through-id", "-1"},
	} {
		if err := run(ctx, args, &bytes.Buffer{}); err == nil {
			t.Fatalf("accepted unsafe preview watermark controls: %v", args)
		}
	}
}
