//go:build linux

package app

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLiveSenderLock580RejectsSameProcessAndReleases(t *testing.T) {
	path := filepath.Join(t.TempDir(), "faucet.db")
	first, err := acquireLiveSenderLock582(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = acquireLiveSenderLock582(path); err == nil {
		t.Fatal("concurrent sender acquired same lock")
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	second, err := acquireLiveSenderLock582(path)
	if err != nil {
		t.Fatalf("lock not released: %v", err)
	}
	defer second.Close()
}

func TestLiveSenderLock581CrossProcess(t *testing.T) {
	path := filepath.Join(t.TempDir(), "faucet.db")
	parent, err := acquireLiveSenderLock582(path)
	if err != nil {
		t.Fatal(err)
	}
	defer parent.Close()
	child := func() string {
		t.Helper()
		cmd := exec.Command(os.Args[0], "-test.run=^TestLiveSenderLock581Child$")
		cmd.Env = append(os.Environ(), "SCAVIUM_LOCK_CHILD_PATH="+path)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("child: %v: %s", err, out)
		}
		return strings.TrimSpace(string(out))
	}
	if got := child(); !strings.Contains(got, "BLOCKED") {
		t.Fatalf("expected blocked, got %q", got)
	}
	if err := parent.Close(); err != nil {
		t.Fatal(err)
	}
	if got := child(); !strings.Contains(got, "ACQUIRED") {
		t.Fatalf("expected acquired, got %q", got)
	}
}

func TestLiveSenderLock581Child(t *testing.T) {
	path := os.Getenv("SCAVIUM_LOCK_CHILD_PATH")
	if path == "" {
		return
	}
	l, err := acquireLiveSenderLock582(path)
	if err != nil {
		os.Stdout.WriteString("BLOCKED")
		return
	}
	defer l.Close()
	os.Stdout.WriteString("ACQUIRED")
}

func TestClose582TimeoutRetainsLockUntilProcessExit(t *testing.T) {
	path := filepath.Join(t.TempDir(), "faucet.db")
	l, err := acquireLiveSenderLock582(path)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	app := &App{cancel: func() {}, closeFuncs: []func(context.Context) error{func(context.Context) error { return l.Close() }}}
	app.wg.Add(1)
	ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond)
	defer cancel()
	if err := app.Close(ctx); err == nil {
		t.Fatal("expected shutdown timeout")
	}
	if _, err := acquireLiveSenderLock582(path); err == nil {
		t.Fatal("lock released while worker active")
	}
	app.wg.Done()
}
