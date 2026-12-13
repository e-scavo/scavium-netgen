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

// A maintenance --database argument is an OS filename, not a SQLite URI.
// A literal ? must not make the preflight inspect one file and the mutation
// phase open another file with an accidentally parsed query string.
func TestMaintenance6179LiteralDatabaseFilenameWithQueryDelimiter(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	path := filepath.Join(dir, "abuse?data.db")
	if err := testfixture.Seed(t, path); err != nil {
		t.Fatal(err)
	}
	dsn := "file:" + (&url.URL{Path: path}).EscapedPath()
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		t.Fatal(err)
	}
	s := sqlite.New(db)
	if err = s.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	_, err = db.ExecContext(ctx, `INSERT INTO abuse_signals (kind,remote_ip,created_at) VALUES ('captcha_failed','2001:0DB8:0:0:0:0:0:0044','2026-12-02T00:00:00Z')`)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	if err = run(ctx, []string{"--database", path, "--apply", "--backup-confirmed", "--page-size", "10"}, &output); err != nil {
		t.Fatalf("valid literal filename rejected: %v", err)
	}
	if !strings.Contains(output.String(), "updated=1") {
		t.Fatalf("not updated: %s", output.String())
	}
	db, err = sql.Open("sqlite", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var ip string
	if err = db.QueryRowContext(ctx, "SELECT remote_ip FROM abuse_signals LIMIT 1").Scan(&ip); err != nil || ip != "2001:db8::44" {
		t.Fatalf("wrong DB updated ip=%q err=%v", ip, err)
	}
	if _, err = os.Stat(filepath.Join(dir, "abuse")); !os.IsNotExist(err) {
		t.Fatalf("stray alternate DB was created: %v", err)
	}
}
