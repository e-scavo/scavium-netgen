//go:build linux

package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
)

func TestRecovery5329RejectsHardlinkedSQLiteBeforeRPC(t *testing.T) {
	path := filepath.Join(t.TempDir(), "faucet.sqlite")
	s, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(filepath.Dir(path), "alias.sqlite")
	if err := os.Link(path, alias); err != nil {
		t.Skipf("hard links unavailable: %v", err)
	}
	var result bytes.Buffer
	err = runRecovery5268(context.Background(), validArgs5269(path, "http://127.0.0.1:1"), &result)
	if err == nil || !strings.Contains(err.Error(), "multiple hard links") {
		t.Fatalf("hardlinked primary was accepted: %v", err)
	}
	err = runRecovery5268(context.Background(), validArgs5269(alias, "http://127.0.0.1:1"), &result)
	if err == nil || !strings.Contains(err.Error(), "multiple hard links") {
		t.Fatalf("hardlinked alias was accepted: %v", err)
	}
	if result.Len() != 0 {
		t.Fatal("reported a successful recovery despite rejected path")
	}
	if err := os.Remove(alias); err != nil {
		t.Fatal(err)
	}
	if err := rejectRecoveryHardlink5329(mustRecoveryStat5329(t, path)); err != nil {
		t.Fatalf("ordinary SQLite file rejected: %v", err)
	}
}

func mustRecoveryStat5329(t *testing.T, path string) os.FileInfo {
	t.Helper()
	info, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	return info
}
