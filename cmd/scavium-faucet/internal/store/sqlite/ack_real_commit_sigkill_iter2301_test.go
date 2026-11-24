package sqlite

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2301: invoke the production Ack method in a separate process, then
// deliberately SIGKILL that process after Ack returns but before its caller
// receives any success response. This is the committed-but-lost-reply boundary.
func TestAck2301CommittedChild(t *testing.T) {
	if os.Getenv("SCAVIUM_ACK2301_CHILD") != "1" {
		return
	}
	s, err := Open(os.Getenv("SCAVIUM_ACK2301_DB"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.Ack(context.Background(), os.Getenv("SCAVIUM_ACK2301_CLAIM"), domain.Transaction{Hash: common.HexToHash(os.Getenv("SCAVIUM_ACK2301_HASH"))}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(os.Getenv("SCAVIUM_ACK2301_READY"), []byte("committed"), 0600); err != nil {
		t.Fatal(err)
	}
	for {
		time.Sleep(time.Second)
	}
}

func TestAck2301To2303RealSIGKILLAfterProductionAckCommit(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires SIGKILL")
	}
	path, claim := setupKilledWriter1085(t)
	ctx := context.Background()
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	token, err := s.AcquireReconciliationFence(ctx, "ack2301-successor", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.ReleaseReconciliationFence(ctx, *token); err != nil {
		t.Fatal(err)
	}
	var hash string
	if err = s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	ready := filepath.Join(t.TempDir(), "committed")
	logPath := filepath.Join(t.TempDir(), "child.log")
	logFile, err := os.Create(logPath)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestAck2301CommittedChild$")
	cmd.Env = append(os.Environ(), "SCAVIUM_ACK2301_CHILD=1", "SCAVIUM_ACK2301_DB="+path, "SCAVIUM_ACK2301_CLAIM="+claim, "SCAVIUM_ACK2301_HASH="+hash, "SCAVIUM_ACK2301_READY="+ready)
	cmd.Stdout, cmd.Stderr = logFile, logFile
	if err = cmd.Start(); err != nil {
		t.Fatal(err)
	}
	reached := false
	for deadline := time.Now().Add(12 * time.Second); time.Now().Before(deadline); {
		if _, e := os.Stat(ready); e == nil {
			reached = true
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if !reached {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		_ = logFile.Close()
		b, _ := os.ReadFile(logPath)
		t.Fatalf("production Ack did not commit: %s", b)
	}
	if err = cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	if err = cmd.Wait(); err == nil {
		t.Fatal("child exited without SIGKILL")
	}
	_ = logFile.Close()
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	assertAck2301Durable(t, reopened, claim)
	// Iter2302: simultaneous retry from separate SQLite connections must fail.
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for _, handle := range []*Store{reopened, second} {
		wg.Add(1)
		go func(h *Store) {
			defer wg.Done()
			results <- h.Ack(ctx, claim, domain.Transaction{Hash: common.HexToHash(hash)})
		}(handle)
	}
	wg.Wait()
	close(results)
	for err := range results {
		if err == nil {
			t.Fatal("replayed Ack after committed child succeeded")
		}
	}
	assertAck2301Durable(t, reopened, claim)
	// Iter2303: a fresh authority generation cannot authorize a second Ack.
	next, err := reopened.AcquireReconciliationFence(ctx, "ack2303-new-generation", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err = reopened.Ack(ctx, claim, domain.Transaction{Hash: common.HexToHash(hash)}); err == nil {
		t.Fatal("new authority replayed committed Ack")
	}
	if err = reopened.ReleaseReconciliationFence(ctx, *next); err != nil {
		t.Fatal(err)
	}
	assertAck2301Durable(t, reopened, claim)
}

func assertAck2301Durable(t *testing.T, s *Store, claim string) {
	t.Helper()
	var status string
	var txCount, journalCount, unresolved int
	ctx := context.Background()
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM transactions WHERE request_id=?`, claim).Scan(&txCount); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NOT NULL`, claim).Scan(&journalCount); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&unresolved); err != nil {
		t.Fatal(err)
	}
	if status != "sent" || txCount != 1 || journalCount != 1 || unresolved != 0 {
		t.Fatalf("durable Ack changed: status=%q tx=%d resolved=%d unresolved=%d", status, txCount, journalCount, unresolved)
	}
}
