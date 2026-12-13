package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestSignedPrepare2462Child(t *testing.T) {
	if os.Getenv("SCAVIUM_2462_CHILD") != "1" {
		return
	}
	s, err := Open(os.Getenv("SCAVIUM_2462_DB"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	hash, raw, sender := signedFixture93(t, 7)
	ctx := context.WithValue(context.Background(), signedPrepareCheckpointKey2460{}, func(stage string) {
		expected := os.Getenv("SCAVIUM_2462_STAGE")
		if expected == "" {
			expected = "precommit"
		}
		if stage != expected {
			return
		}
		if err := os.WriteFile(os.Getenv("SCAVIUM_2462_READY"), []byte(stage), 0600); err != nil {
			t.Fatal(err)
		}
		select {} // parent kills process at the selected commit boundary
	})
	t.Fatalf("unexpected signed prepare return: %v", s.PrepareSignedTransaction(ctx, "prepare-2462", hash, raw, 7, sender, 31337))
}

// Iter2462: kill the OS process after the journal INSERT but before COMMIT.
// A new process/connection must see no partial journal and be able to prepare.
func TestSignedPrepare2462SIGKILLBeforeCommit(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("requires Linux SIGKILL")
	}
	path := filepath.Join(t.TempDir(), "prepare.db")
	ready := filepath.Join(t.TempDir(), "ready")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.db.ExecContext(context.Background(), `INSERT INTO requests (id,address,amount_wei,status,created_at,updated_at) VALUES (?, ?, '1', 'sending', '2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, "prepare-2462", common.HexToAddress("0x1234").Hex())
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestSignedPrepare2462Child$")
	cmd.Env = append(os.Environ(), "SCAVIUM_2462_CHILD=1", "SCAVIUM_2462_DB="+path, "SCAVIUM_2462_READY="+ready)
	if err = cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if cmd.ProcessState == nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	}()
	deadline := time.Now().Add(12 * time.Second)
	found := false
	for time.Now().Before(deadline) {
		if _, err := os.Stat(ready); err == nil {
			found = true
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	if !found {
		t.Fatal("signed INSERT checkpoint not reached")
	}
	if err = cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = cmd.Wait()
	successor, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer successor.Close()
	ctx := context.Background()
	count, err := successor.UnresolvedSignedTransactionCount(ctx)
	if err != nil || count != 0 {
		t.Fatalf("uncommitted journal visible: count=%d err=%v", count, err)
	}
	hash, raw, sender := signedFixture93(t, 7)
	if err = successor.PrepareSignedTransaction(ctx, "prepare-2462", hash, raw, 7, sender, 31337); err != nil {
		t.Fatal(err)
	}
	count, err = successor.UnresolvedSignedTransactionCount(ctx)
	if err != nil || count != 1 {
		t.Fatalf("recovery count=%d err=%v", count, err)
	}
}
