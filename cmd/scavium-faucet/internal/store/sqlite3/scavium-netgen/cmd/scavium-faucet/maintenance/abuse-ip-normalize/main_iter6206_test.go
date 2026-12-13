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

type appendAfterFirstPreview6206 struct {
	bytes.Buffer
	after  func() error
	called bool
}

func (w *appendAfterFirstPreview6206) Write(p []byte) (int, error) {
	n, err := w.Buffer.Write(p)
	if err == nil && !w.called && strings.Contains(string(p), "preview-page=1 ") {
		w.called = true
		if err := w.after(); err != nil {
			return n, err
		}
	}
	return n, err
}

// A multi-page preview must not chase newly appended signals forever: the
// high-water mark should be fixed at the start of this one CLI invocation.
func TestMaintenance6206PreviewUsesFixedHighWaterUnderConcurrentAppends(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "highwater.db")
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
	insert := func(ip string) error {
		_, err := db.ExecContext(ctx, `INSERT INTO abuse_signals (kind,remote_ip,created_at) VALUES ('captcha_failed',?,'2026-12-01T00:00:00Z')`, ip)
		return err
	}
	for _, ip := range []string{"::ffff:192.0.2.1", "::ffff:192.0.2.2"} {
		if err = insert(ip); err != nil {
			t.Fatal(err)
		}
	}
	out := &appendAfterFirstPreview6206{after: func() error { return insert("::ffff:192.0.2.3") }}
	if err = run(ctx, []string{"--database", path, "--preview", "--page-size", "1", "--max-pages", "5"}, out); err != nil {
		t.Fatal(err)
	}
	if !out.called {
		t.Fatal("concurrent write was not invoked")
	}
	report := out.String()
	if !strings.Contains(report, "preview-total-scanned=2 ") || !strings.Contains(report, "through-id=2") || !strings.Contains(report, "complete=true") {
		t.Fatalf("preview included rows appended after start, or omitted its checkpoint fence: %s", report)
	}
	var count int
	if err = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM abuse_signals").Scan(&count); err != nil || count != 3 {
		t.Fatalf("writer did not append: count=%d, err=%v", count, err)
	}
}
