package main

import (
	"bytes"
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"

	_ "modernc.org/sqlite"
)

func TestMaintenance6188ReadOnlyPreflightVerifiesTargetTable(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "damaged-abuse.db")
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
	if _, err = db.ExecContext(ctx, "DROP TABLE abuse_signals"); err != nil {
		t.Fatal(err)
	}
	db.Close()
	if err = run(ctx, []string{"--database", path, "--verify-only"}, &bytes.Buffer{}); err == nil {
		t.Fatal("read-only preflight certified a database without abuse_signals")
	}
}
