//go:build linux

package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const signerKey588 = "ac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80"

func TestSignerIdentityLock588AcrossDatabases(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	first, err := acquireSignerIdentityLock588(31337, signerKey588)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	if other, err := acquireSignerIdentityLock588(31337, signerKey588); err == nil {
		other.Close()
		t.Fatal("same signer and chain acquired twice")
	}
	second, err := acquireSignerIdentityLock588(31338, signerKey588)
	if err != nil {
		t.Fatalf("different chain should not contend: %v", err)
	}
	second.Close()
	cmd := exec.Command(os.Args[0], "-test.run=^TestSignerIdentityLock588Child$")
	cmd.Env = append(os.Environ(), "HOME="+home, "SCAVIUM_SIGNER_LOCK_CHILD=1")
	out, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(out), "BLOCKED") {
		t.Fatalf("cross-process contention: %v %s", err, out)
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := acquireSignerIdentityLock588(31337, signerKey588)
	if err != nil {
		t.Fatalf("reacquire after close: %v", err)
	}
	reopened.Close()
}

func TestSignerIdentityLock588Child(t *testing.T) {
	if os.Getenv("SCAVIUM_SIGNER_LOCK_CHILD") != "1" {
		return
	}
	l, err := acquireSignerIdentityLock588(31337, signerKey588)
	if err != nil {
		os.Stdout.WriteString("BLOCKED")
		return
	}
	l.Close()
	os.Stdout.WriteString("ACQUIRED")
}

func TestSignerIdentityLock588FailClosed(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	if _, err := acquireSignerIdentityLock588(0, signerKey588); err == nil {
		t.Fatal("zero chain accepted")
	}
	if _, err := acquireSignerIdentityLock588(1, "bad-key"); err == nil {
		t.Fatal("invalid key accepted")
	}
	dir := filepath.Join(os.Getenv("HOME"), ".scavium-faucet-sender-locks")
	if err := os.Mkdir(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if _, err := acquireSignerIdentityLock588(1, signerKey588); err == nil {
		t.Fatal("insecure directory accepted")
	}
}
