package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestPX1ReadOnlyLegacyInventory6475(t *testing.T) {
	source := source6330(t, false) // migration 001 only
	before, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	var result bytes.Buffer
	if err := run(context.Background(), []string{"--database", source, "--inspect-only", "--expect-before-migrations", "1"}, &result); err != nil {
		t.Fatal(err)
	}
	var evidence struct {
		Status   string           `json:"status"`
		Before   int              `json:"before_migrations"`
		Expected int              `json:"expected_migrations"`
		Rows     map[string]int64 `json:"preserved_row_inventory"`
		Scope    string           `json:"scope"`
	}
	if err := json.Unmarshal(result.Bytes(), &evidence); err != nil {
		t.Fatal(err)
	}
	known, err := migrationNames6330()
	if err != nil {
		t.Fatal(err)
	}
	if evidence.Status != "passed" || evidence.Before != 1 || evidence.Expected != len(known) || evidence.Rows == nil {
		t.Fatalf("bad inventory: %+v", evidence)
	}
	if evidence.Scope == "" {
		t.Fatal("missing no-upgrade scope")
	}
	after, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Fatal("inspect-only modified source SQLite")
	}
	for _, args := range [][]string{
		{"--database", source, "--inspect-only", "--expect-before-migrations", "68"},
		{"--database", source, "--inspect-only", "--output-dir", filepath.Join(t.TempDir(), "bundle")},
		{"--inspect-only", "--verify-bundle", "/tmp/not-existing"},
	} {
		var b bytes.Buffer
		if err := run(context.Background(), args, &b); err == nil || b.Len() != 0 {
			t.Fatalf("unsafe inspect accepted or printed success: %v", args)
		}
	}
	linked := filepath.Join(t.TempDir(), "linked.sqlite")
	if err := os.Symlink(source, linked); err != nil {
		t.Fatal(err)
	}
	if err := run(context.Background(), []string{"--database", linked, "--inspect-only"}, &bytes.Buffer{}); err == nil {
		t.Fatal("read-only inspector accepted a symbolic link to an SQLite file")
	}
}
