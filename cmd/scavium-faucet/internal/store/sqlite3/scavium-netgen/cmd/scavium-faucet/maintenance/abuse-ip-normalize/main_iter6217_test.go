package main

import (
	"bytes"
	"context"
	"database/sql"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"

	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"

	_ "modernc.org/sqlite"
)

func TestMaintenance6217ApplyBoundedByPreviewHighWater(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "apply-highwater?literal.db")
	if err := testfixture.Seed(t, path); err != nil {
		t.Fatal(err)
	}
	dsn := "file:" + (&url.URL{Path: path}).EscapedPath()
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		t.Fatal(err)
	}
	s := sqlite.New(db)
	if err := s.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	for _, ip := range []string{"::ffff:192.0.2.12", "::ffff:192.0.2.13"} {
		if _, err := db.ExecContext(ctx, `INSERT INTO abuse_signals (kind,remote_ip,created_at) VALUES ('captcha_failed',?,'2026-12-01T00:00:00Z')`, ip); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := run(ctx, []string{"--database", path, "--preview", "--page-size", "1", "--max-pages", "5"}, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "through-id=2") {
		t.Fatalf("preview missing highwater %s", out.String())
	}
	db, err = sql.Open("sqlite", dsn)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO abuse_signals (kind,remote_ip,created_at) VALUES ('captcha_failed','::ffff:192.0.2.14','2026-12-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := run(ctx, []string{"--database", path, "--apply", "--backup-confirmed", "--through-id", "2", "--page-size", "1", "--max-pages", "5"}, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "next-id=2 complete=true") {
		t.Fatalf("apply not bounded %q", out.String())
	}
	db, err = sql.Open("sqlite", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var latest string
	if err := db.QueryRowContext(ctx, `SELECT remote_ip FROM abuse_signals WHERE id=3`).Scan(&latest); err != nil || latest != "::ffff:192.0.2.14" {
		t.Fatalf("late IP changed: %q %v", latest, err)
	}
}
