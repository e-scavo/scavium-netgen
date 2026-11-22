package sqlite

import (
	"context"
	"errors"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

// This helper holds a live, uncommitted SQLite write transaction. Its signal
// is emitted after the write but before COMMIT; killing the process tests
// recovery of the actual SQLite journal, not a graceful rollback path.
func TestIter1662UncommittedChild(t *testing.T) {
	if os.Getenv("SCAVIUM_ITER1662_CHILD") != "1" {
		return
	}
	s, err := Open(os.Getenv("SCAVIUM_ITER1662_DB"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	tx, err := s.db.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(`CREATE TABLE iter1662_uncommitted (marker TEXT NOT NULL)`); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(`INSERT INTO iter1662_uncommitted(marker) VALUES ('pending')`); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(os.Getenv("SCAVIUM_ITER1662_READY"), []byte("written-not-committed"), 0600); err != nil {
		t.Fatal(err)
	}
	for {
		time.Sleep(time.Second)
	}
}

func TestIter1662SIGKILLDuringSQLiteTransaction(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires Unix process kill semantics")
	}
	s := openTempStore(t)
	path := iter1659Path(t, s)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	ready := filepath.Join(t.TempDir(), "ready")
	cmd := exec.Command(os.Args[0], "-test.run=^TestIter1662UncommittedChild$")
	cmd.Env = append(os.Environ(), "SCAVIUM_ITER1662_CHILD=1", "SCAVIUM_ITER1662_DB="+path, "SCAVIUM_ITER1662_READY="+ready)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if cmd.ProcessState == nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	}()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(ready); err == nil {
			break
		}
		if cmd.ProcessState != nil {
			t.Fatal("child exited before signaling")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if _, err := os.Stat(ready); err != nil {
		t.Fatalf("child did not reach uncommitted write: %v", err)
	}
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Wait(); err == nil {
		t.Fatal("child exited without forced kill")
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	if tableExists(t, reopened.db, "iter1662_uncommitted") {
		t.Fatal("uncommitted DDL survived killed process")
	}
	claim := testClaim("iter1662-successor")
	claim.AmountWei = big.NewInt(7)
	saved, err := reopened.CreateClaimWithIdempotency(context.Background(), claim, "iter1662-key")
	if err != nil {
		t.Fatalf("successor write after crash: %v", err)
	}
	replay := testClaim("iter1662-replay")
	replay.AmountWei = big.NewInt(7)
	again, err := reopened.CreateClaimWithIdempotency(context.Background(), replay, "iter1662-key")
	if err != nil || again.ID != saved.ID {
		t.Fatalf("successor idempotency after recovery: got=%+v err=%v", again, err)
	}
	_, err = reopened.GetClaim(context.Background(), "iter1662-replay")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("duplicate claim after recovery: %v", err)
	}
}
