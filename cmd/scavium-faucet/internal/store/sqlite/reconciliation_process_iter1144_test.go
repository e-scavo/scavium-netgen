package sqlite

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Iter1144: the child is a separate OS process running the real renewing
// reconciliation entrypoint, rather than a second connection in one process.
type processBlockedReceipt1144 struct{ *reconciliationRPC86 }

func (r *processBlockedReceipt1144) TransactionReceipt(ctx context.Context, _ common.Hash) (*types.Receipt, error) {
	fmt.Println("FENCE1144_RPC_ACTIVE")
	_ = os.Stdout.Sync()
	<-ctx.Done()
	return nil, ctx.Err()
}
func TestFence1144OperatorChild(t *testing.T) {
	if os.Getenv("SCAVIUM_1144_CHILD") != "yes" {
		return
	}
	s, err := Open(os.Getenv("SCAVIUM_1144_DB"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	rpc := &processBlockedReceipt1144{&reconciliationRPC86{chainID: 31337, height: 110}}
	_, err = s.ReconcileConfirmedSignedTransactionsRenewing348(context.Background(), rpc, 3, "process-1144", 6*time.Second, 1)
	if err != nil {
		t.Fatal(err)
	}
}
func startBlockedProcess1144(t *testing.T, path string) *exec.Cmd {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^TestFence1144OperatorChild$", "-test.v")
	cmd.Env = append(os.Environ(), "SCAVIUM_1144_CHILD=yes", "SCAVIUM_1144_DB="+path)
	pipe, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err = cmd.Start(); err != nil {
		t.Fatal(err)
	}
	ready := make(chan error, 1)
	go func() {
		scan := bufio.NewScanner(pipe)
		for scan.Scan() {
			if strings.Contains(scan.Text(), "FENCE1144_RPC_ACTIVE") {
				ready <- nil
				return
			}
		}
		ready <- fmt.Errorf("child exited before RPC: %v", scan.Err())
	}()
	select {
	case err := <-ready:
		if err != nil {
			cmd.Process.Kill()
			cmd.Wait()
			t.Fatal(err)
		}
	case <-time.After(10 * time.Second):
		cmd.Process.Kill()
		cmd.Wait()
		t.Fatal("child RPC timeout")
	}
	return cmd
}
func TestFence1144IndependentProcessExclusionAndKillRecovery(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	var path string
	if err := s.db.QueryRow(`SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	cmd := startBlockedProcess1144(t, path)
	defer func() {
		if cmd.ProcessState == nil {
			cmd.Process.Kill()
			cmd.Wait()
		}
	}()
	if token, err := s.AcquireReconciliationFence(context.Background(), "contender-1144", time.Second); err == nil {
		s.ReleaseReconciliationFence(context.Background(), *token)
		t.Fatal("concurrent process stole live lease")
	}
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Wait(); err == nil {
		t.Fatal("child should be killed")
	}
	// A killed process cannot release its lease; expiration is the only takeover path.
	waitKilledFenceExpiry2238(t, s)
	token, err := s.AcquireReconciliationFence(context.Background(), "successor-1144", 15*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer s.ReleaseReconciliationFence(context.Background(), *token)
	resolveAfterKill1085(t, s, id, *token)
}

// Iter1145: the child must renew its lease while RPC is blocked. An operator
// must not take over merely because the initial TTL elapsed.
func TestFence1145IndependentProcessHeartbeatPreventsTakeover(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	var path string
	if err := s.db.QueryRow(`SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	cmd := startBlockedProcess1144(t, path)
	defer func() {
		if cmd.ProcessState == nil {
			cmd.Process.Kill()
			cmd.Wait()
		}
	}()
	initial := processFenceExpiry2238(t, s)
	// Cross the observed lease expiry while the RPC remains blocked. Require
	// a durable extension as well as exclusion, not merely a live child PID.
	if remaining := time.Until(initial); remaining > 0 {
		time.Sleep(remaining + 20*time.Millisecond)
	}
	if renewed := processFenceExpiry2238(t, s); !renewed.After(initial) || !renewed.After(time.Now()) {
		t.Fatalf("heartbeat did not extend durable expiry: initial=%v renewed=%v", initial, renewed)
	}
	if token, err := s.AcquireReconciliationFence(context.Background(), "contender-1145", time.Second); err == nil {
		s.ReleaseReconciliationFence(context.Background(), *token)
		t.Fatal("lease stolen despite live process heartbeat")
	}
	assertPendingWithoutProof320(t, s, id)
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Wait(); err == nil {
		t.Fatal("expected killed child")
	}
	waitKilledFenceExpiry2238(t, s)
	token, err := s.AcquireReconciliationFence(context.Background(), "successor-1145", 15*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer s.ReleaseReconciliationFence(context.Background(), *token)
	resolveAfterKill1085(t, s, id, *token)
}

func processFenceExpiry2238(t *testing.T, s *Store) time.Time {
	t.Helper()
	var raw string
	if err := s.db.QueryRow(`SELECT expires_at FROM reconciliation_fence WHERE id=1`).Scan(&raw); err != nil {
		t.Fatal(err)
	}
	expiry, err := time.Parse(time.RFC3339Nano, raw)
	if err != nil {
		t.Fatal(err)
	}
	return expiry
}

func waitKilledFenceExpiry2238(t *testing.T, s *Store) {
	t.Helper()
	if remaining := time.Until(processFenceExpiry2238(t, s)); remaining > 0 {
		time.Sleep(remaining + 20*time.Millisecond)
	}
}
