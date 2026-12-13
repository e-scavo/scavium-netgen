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

func TestMaintenance6232ReadOnlyPostcheckRejectsResidualAliasesAndUnfinishedScan(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "postcheck.db")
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
	for _, ip := range []string{"2001:0DB8:0:0:0:0:0:0001", "192.0.2.3", "invalid"} {
		if _, err := db.ExecContext(ctx, `INSERT INTO abuse_signals(kind,remote_ip,created_at) VALUES('captcha_failed',?,'2026-01-01T00:00:00Z')`, ip); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	args := []string{"--database", path, "--check-normalized", "--through-id", "3", "--page-size", "3"}
	err = run(ctx, args, &out)
	if err == nil || !strings.Contains(out.String(), "remaining-aliases=1") {
		t.Fatalf("postcheck accepted unnormalized evidence: err=%v output=%s", err, out.String())
	}
	if !strings.Contains(out.String(), "invalid=1") {
		t.Fatalf("missing invalid count: %s", out.String())
	}
	out.Reset()
	if err := run(ctx, []string{"--database", path, "--apply", "--backup-confirmed", "--through-id", "3"}, &out); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := run(ctx, args, &out); err != nil || !strings.Contains(out.String(), "alias-free=true") || !strings.Contains(out.String(), "invalid=1") {
		t.Fatalf("clean bounded check err=%v output=%s", err, out.String())
	}
	out.Reset()
	incomplete := []string{"--database", path, "--check-normalized", "--through-id", "3", "--page-size", "1", "--max-pages", "1"}
	if err := run(ctx, incomplete, &out); err == nil || !strings.Contains(out.String(), "complete=false") {
		t.Fatalf("partial scan incorrectly certified: err=%v output=%s", err, out.String())
	}
	for _, extras := range [][]string{{"--apply", "--backup-confirmed"}, {"--preview"}, {"--verify-only"}} {
		combined := append(append([]string{}, args...), extras...)
		if err := run(ctx, combined, &out); err == nil {
			t.Fatalf("postcheck combined with unsafe mode: %v", extras)
		}
	}
	if err := run(ctx, []string{"--database", path, "--check-normalized"}, &out); err == nil {
		t.Fatal("postcheck without explicit through-id accepted")
	}
}
