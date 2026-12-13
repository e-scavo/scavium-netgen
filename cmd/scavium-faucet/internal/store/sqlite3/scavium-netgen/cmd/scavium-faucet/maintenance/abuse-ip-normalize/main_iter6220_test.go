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

func TestMaintenance6220ApplyReportsBoundedPartialAndCompleteResume(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "report.db")
	if err := testfixture.Seed(t, path); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", "file:"+(&url.URL{Path: path}).EscapedPath())
	if err != nil {
		t.Fatal(err)
	}
	s := sqlite.New(db)
	if err := s.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		if _, err := db.ExecContext(ctx, `INSERT INTO abuse_signals(kind,remote_ip,created_at) VALUES('captcha_failed','::ffff:192.0.2.77','2026-12-01T00:00:00Z')`); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	args := []string{"--database", path, "--apply", "--backup-confirmed", "--through-id", "2", "--page-size", "1", "--max-pages", "1"}
	if err := run(ctx, args, &out); err != nil {
		t.Fatal(err)
	}
	for _, msg := range []string{"page=1", "complete=false through-id=2", "apply-total-scanned=1 updated=1 next-id=1 complete=false through-id=2"} {
		if !strings.Contains(out.String(), msg) {
			t.Fatalf("missing %q in %s", msg, out.String())
		}
	}
	out.Reset()
	args = append(args, "--after-id", "1")
	if err := run(ctx, args, &out); err != nil {
		t.Fatal(err)
	}
	for _, msg := range []string{"complete=true through-id=2", "apply-total-scanned=1 updated=1 next-id=2 complete=true through-id=2"} {
		if !strings.Contains(out.String(), msg) {
			t.Fatalf("missing %q in %s", msg, out.String())
		}
	}
}
