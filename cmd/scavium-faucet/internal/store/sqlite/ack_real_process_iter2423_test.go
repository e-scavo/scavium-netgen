package sqlite

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2423: unlike the independent-handle test, each contender has its own
// process address space, connection pool and SQLite transaction scheduler.
func TestAck2423IndependentProcessChild(t *testing.T) {
	if os.Getenv("SCAVIUM_2423_CHILD") != "1" {
		return
	}
	s, err := Open(os.Getenv("SCAVIUM_2423_DB"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	claim := os.Getenv("SCAVIUM_2423_CLAIM")
	hash := common.HexToHash(os.Getenv("SCAVIUM_2423_HASH"))
	// Both success and a rejected replay are safe. Only durable state decides.
	if err := s.Ack(ctx, claim, domain.Transaction{Hash: hash}); err != nil {
		t.Logf("safe competing ACK rejection: %v", err)
	}
}

func TestAck2423SIGKILLRecoveryAcrossIndependentProcesses(t *testing.T) {
	path, claim := setupKilledWriter1085(t)
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	token, err := s.AcquireReconciliationFence(ctx, "ack2423-successor", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.ReleaseReconciliationFence(ctx, *token); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	outputs := make(chan string, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			cmd := exec.Command(os.Args[0], "-test.run=^TestAck2423IndependentProcessChild$", "-test.v")
			cmd.Env = append(os.Environ(), "SCAVIUM_2423_CHILD=1", "SCAVIUM_2423_DB="+path, "SCAVIUM_2423_CLAIM="+claim, "SCAVIUM_2423_HASH="+hash)
			out, err := cmd.CombinedOutput()
			if err != nil {
				outputs <- "child failed: " + err.Error() + " " + string(out)
			} else {
				outputs <- ""
			}
		}()
	}
	wg.Wait()
	close(outputs)
	for out := range outputs {
		if out != "" {
			t.Fatal(out)
		}
	}
	var payments, unresolved int
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM transactions WHERE request_id=?`, claim).Scan(&payments); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&unresolved); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if payments != 1 || unresolved != 0 || !strings.EqualFold(status, "sent") {
		t.Fatalf("process ACK convergence payments=%d unresolved=%d status=%q", payments, unresolved, status)
	}
}

// Iter2424: real subprocesses must not acknowledge while a successor's
// durable lease remains live. After its authorized release, one subprocess
// may complete the journal, and replay must remain idempotent.
func TestAck2424ActiveFenceBlocksIndependentProcesses(t *testing.T) {
	path, claim := setupKilledWriter1085(t)
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	token, err := s.AcquireReconciliationFence(ctx, "ack2424-successor", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	runChild := func() {
		t.Helper()
		cmd := exec.Command(os.Args[0], "-test.run=^TestAck2423IndependentProcessChild$", "-test.v")
		cmd.Env = append(os.Environ(), "SCAVIUM_2423_CHILD=1", "SCAVIUM_2423_DB="+path, "SCAVIUM_2423_CLAIM="+claim, "SCAVIUM_2423_HASH="+hash)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("child error %v: %s", err, out)
		}
	}
	runChild()
	var payments, unresolved int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM transactions WHERE request_id=?`, claim).Scan(&payments); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&unresolved); err != nil {
		t.Fatal(err)
	}
	if payments != 0 || unresolved != 1 {
		t.Fatalf("active fence bypass payments=%d unresolved=%d", payments, unresolved)
	}
	if err := s.ReleaseReconciliationFence(ctx, *token); err != nil {
		t.Fatal(err)
	}
	runChild()
	runChild()
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM transactions WHERE request_id=?`, claim).Scan(&payments); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&unresolved); err != nil {
		t.Fatal(err)
	}
	if payments != 1 || unresolved != 0 {
		t.Fatalf("post-release replay payments=%d unresolved=%d", payments, unresolved)
	}
}
