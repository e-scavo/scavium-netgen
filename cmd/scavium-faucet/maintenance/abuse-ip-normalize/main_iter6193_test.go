package main

import (
	"bytes"
	"context"
	"errors"
	"path/filepath"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
)

func TestMaintenance6193VerifyOnlyHonorsAlreadyCanceledContext(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cancel-verify.db")
	s, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	s.Close()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err = run(ctx, []string{"--database", path, "--verify-only"}, &bytes.Buffer{})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled verify-only should not report success: %v", err)
	}
}
