package main

import (
	"bytes"
	"context"
	"database/sql"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"

	_ "modernc.org/sqlite"
)

func TestMaintenance6189PreviewReadOnlyAndMutuallyExclusive(t *testing.T) {
	ctx := context.Background()
	plain := filepath.Join(t.TempDir(), "preview.db")
	s, err := testfixture.Open(t, plain)
	if err != nil {
		t.Fatal(err)
	}
	s.Close()
	db, err := sql.Open("sqlite", plain)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.ExecContext(ctx, `INSERT INTO abuse_signals (kind,remote_ip,created_at) VALUES ('captcha_failed','2001:0DB8:0:0:0:0:0:0044',?)`, time.Now().UTC().Format(time.RFC3339Nano))
	if err != nil {
		t.Fatal(err)
	}
	db.Close()
	var out bytes.Buffer
	if err := run(ctx, []string{"--database", plain, "--preview", "--page-size", "1", "--max-pages", "2"}, &out); err != nil {
		t.Fatalf("read-only preview failed: %v", err)
	}
	if !strings.Contains(out.String(), "would-update=1") || !strings.Contains(out.String(), "invalid=0") || !strings.Contains(out.String(), "next-id=1") {
		t.Fatalf("unexpected preview output %q", out.String())
	}
	db, err = sql.Open("sqlite", plain)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var raw string
	if err := db.QueryRowContext(ctx, `SELECT remote_ip FROM abuse_signals WHERE id=1`).Scan(&raw); err != nil {
		t.Fatal(err)
	}
	if raw != "2001:0DB8:0:0:0:0:0:0044" {
		t.Fatalf("preview changed original evidence %q", raw)
	}
	for _, flags := range [][]string{{"--preview", "--apply", "--backup-confirmed"}, {"--preview", "--verify-only"}, {"--preview", "--backup-confirmed"}} {
		args := append([]string{"--database", plain}, flags...)
		if err := run(ctx, args, &bytes.Buffer{}); err == nil {
			t.Errorf("accepted incompatible flags %v", flags)
		}
	}
}
