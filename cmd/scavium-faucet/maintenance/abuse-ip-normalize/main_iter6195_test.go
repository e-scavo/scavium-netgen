package main

import (
	"bytes"
	"context"
	"database/sql"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"

	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"

	_ "modernc.org/sqlite"
)

func TestMaintenance6195PreviewLiteralQuestionFilenameAndNoDatabaseCreation(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	path := filepath.Join(dir, "preview?literal.db")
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
	if _, err := db.ExecContext(ctx, `INSERT INTO abuse_signals(kind,remote_ip,created_at) VALUES ('captcha_failed','::ffff:192.0.2.33','2026-12-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	if err := run(ctx, []string{"--database", path, "--preview", "--page-size", "1"}, &output); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), "would-update=1") || !strings.Contains(output.String(), "complete=true") || !strings.Contains(output.String(), "through-id=1") {
		t.Fatalf("missing bounded report: %q", output.String())
	}
	if _, err := os.Stat(filepath.Join(dir, "preview")); !os.IsNotExist(err) {
		t.Fatalf("unexpected alternate filename: %v", err)
	}
	db, err = sql.Open("sqlite", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var raw string
	if err := db.QueryRowContext(ctx, "SELECT remote_ip FROM abuse_signals WHERE id=1").Scan(&raw); err != nil || raw != "::ffff:192.0.2.33" {
		t.Fatalf("preview modified data or opened another DB: %q %v", raw, err)
	}
}
