package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRecovery5318RejectInvalidPortBeforeDial(t *testing.T) {
	for _, endpoint := range []string{"http://localhost:0", "https://localhost:65536", "wss://localhost:9999999999", "ws://localhost:-1"} {
		if validRecoveryRPC5291(endpoint) {
			t.Errorf("invalid RPC port accepted: %s", endpoint)
		}
	}
	for _, endpoint := range []string{"http://localhost", "http://localhost:1", "https://localhost:65535", "ws://[::1]:8546"} {
		if !validRecoveryRPC5291(endpoint) {
			t.Errorf("valid RPC endpoint rejected: %s", endpoint)
		}
	}
}

func TestRecovery5319DatabaseInodeFence(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "faucet.db")
	if err := os.WriteFile(path, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	original, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := sameRecoveryDatabase5319(path, original); err != nil {
		t.Fatal(err)
	}
	replacement := filepath.Join(dir, "other.db")
	if err := os.WriteFile(replacement, []byte("other"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(replacement, path); err != nil {
		t.Fatal(err)
	}
	if err := sameRecoveryDatabase5319(path, original); err == nil || !strings.Contains(err.Error(), "changed") {
		t.Fatalf("replacement not detected: %v", err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(dir, "unrelated"), path); err != nil {
		t.Skip(err)
	}
	if err := sameRecoveryDatabase5319(path, original); err == nil {
		t.Fatal("symlink accepted")
	}
}
