package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"

	_ "modernc.org/sqlite"
)

func createRecoveryDB6411(t *testing.T) string {
	t.Helper()
	file := filepath.Join(t.TempDir(), "recovery6411.db")
	s, err := testfixture.Open(t, file)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	renamed := filepath.Join(filepath.Dir(file), "recovery?special#6411.db")
	if err := os.Rename(file, renamed); err != nil {
		t.Fatal(err)
	}
	return renamed
}

func TestRecoveryInspection6411ReadOnlyAndNoImplicitMigrations(t *testing.T) {
	ctx := context.Background()
	missing := filepath.Join(t.TempDir(), "missing.db")
	if _, err := inspect6410(ctx, missing, 31337); err == nil {
		t.Fatal("created missing file")
	}
	if _, err := os.Stat(missing); !os.IsNotExist(err) {
		t.Fatalf("missing file changed: %v", err)
	}
	blank := filepath.Join(t.TempDir(), "blank.db")
	if err := os.WriteFile(blank, []byte{}, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := inspect6410(ctx, blank, 31337); err == nil {
		t.Fatal("empty schema reported healthy")
	}
	if stat, err := os.Stat(blank); err != nil || stat.Size() != 0 {
		t.Fatalf("empty file modified: %v %v", stat, err)
	}
	file := createRecoveryDB6411(t)
	before, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	if err := run6410(ctx, []string{"--database", file, "--chain-id", "31337"}, &output); err != nil {
		t.Fatal(err)
	}
	var report Report6410
	if err := json.Unmarshal(output.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if report.Status != "no_broadcast_marker" || report.MarkerPresent || report.UnresolvedSigned != 0 {
		t.Fatalf("unexpected inventory: %+v", report)
	}
	after, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Fatal("read-only CLI modified database")
	}
	if _, err := inspect6410(ctx, file, 0); err == nil {
		t.Fatal("missing expected chain ID accepted")
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := inspect6410(canceled, file, 31337); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel: %v", err)
	}
}

func TestRecoveryInspection6411PendingUnverifiedAlwaysRequiresReview(t *testing.T) {
	file := createRecoveryDB6411(t)
	// The marker alone, even with syntactically valid claim/hash, proves no payout.
	conn, err := sql.Open("sqlite", "file:"+(&url.URL{Path: file}).EscapedPath()+"?mode=rw")
	if err != nil {
		t.Fatal(err)
	}
	hash := "0x" + strings.Repeat("a", 64)
	if _, err = conn.Exec(`INSERT INTO broadcast_inflight(id,claim_id,tx_hash) VALUES(1,'pending-6411',?)`, hash); err != nil {
		t.Fatal(err)
	}
	_ = conn.Close()
	var out bytes.Buffer
	err = run6410(context.Background(), []string{"--database", file, "--chain-id", "31337"}, &out)
	if !errors.Is(err, ErrManualReview6410) {
		t.Fatalf("marker was authorized: %v / %s", err, &out)
	}
	var report Report6410
	if err := json.Unmarshal(out.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if report.Status != "contradictory_pending_barrier" || !report.MarkerPresent || report.JournalVerified {
		t.Fatalf("wrong safety classification: %+v", report)
	}
}
