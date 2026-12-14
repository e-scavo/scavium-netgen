package sqlite

import (
	"context"
	"fmt"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Iter3898: independent processes compete for the same durable fence.
// A barrier-free handoff may be resolved once, never once per process.
func TestBroadcast3898ConcurrentProcessesSingleReconciliation(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "concurrent.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	hash, raw, sender := signedFixture93(t, 3898)
	claim := "handoff-concurrent-3898"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, claim, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, claim, hash, raw, 3898, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err = s.BeginSignedBroadcast(ctx, claim, hash); err != nil {
		t.Fatal(err)
	}
	s.broadcastLockMu.Lock()
	unlockBroadcastFile(s.broadcastLock)
	s.broadcastLock = nil
	s.broadcastLockMu.Unlock()
	header := &types.Header{Number: big.NewInt(100), Extra: []byte("3895")}
	rpc := &reconciliationRPC86{chainID: 31337, height: 110, header: header, receipt: &types.Receipt{TxHash: hash, BlockNumber: big.NewInt(100), BlockHash: header.Hash(), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	if err = s.ReleaseVerifiedBroadcastBarrierStrict2767(ctx, rpc, 3); err != nil {
		t.Fatal(err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	gate := filepath.Join(filepath.Dir(path), "start")
	const workers = 4
	type result struct {
		out string
		err error
	}
	results := make([]result, workers)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			cmd := exec.Command(os.Args[0], "-test.run=^TestBroadcast3898Child$")
			cmd.Env = append(os.Environ(), "SCAVIUM_3898_CHILD=1", "SCAVIUM_3898_DB="+path, "SCAVIUM_3898_HASH="+hash.Hex(), "SCAVIUM_3898_GATE="+gate, fmt.Sprintf("SCAVIUM_3898_RUN=%d", i))
			out, e := cmd.CombinedOutput()
			results[i] = result{string(out), e}
		}(i)
	}
	// The children wait for the same gate; no fixed sleep inside the critical section.
	time.Sleep(250 * time.Millisecond)
	if err = os.WriteFile(gate, []byte("go"), 0600); err != nil {
		t.Fatal(err)
	}
	wg.Wait()
	resolved := 0
	for i, r := range results {
		if r.err != nil {
			t.Fatalf("child %d: %v %s", i, r.err, r.out)
		}
		if strings.Contains(r.out, "RESOLVED_3898=1") {
			resolved++
		} else if !strings.Contains(r.out, "RESOLVED_3898=0") {
			t.Fatalf("child %d: %s", i, r.out)
		}
	}
	if resolved != 1 {
		t.Fatalf("resolved children=%d; results=%+v", resolved, results)
	}
	check, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer check.Close()
	var status string
	var proofs, pending, barriers int
	if err = check.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if err = check.db.QueryRowContext(ctx, `SELECT count(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil {
		t.Fatal(err)
	}
	if err = check.db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&pending); err != nil {
		t.Fatal(err)
	}
	if err = check.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&barriers); err != nil {
		t.Fatal(err)
	}
	if status != "confirmed" || proofs != 1 || pending != 0 || barriers != 0 {
		t.Fatalf("status=%s proofs=%d pending=%d barriers=%d", status, proofs, pending, barriers)
	}
}

func TestBroadcast3898Child(t *testing.T) {
	if os.Getenv("SCAVIUM_3898_CHILD") != "1" {
		return
	}
	gate := os.Getenv("SCAVIUM_3898_GATE")
	deadline := time.Now().Add(10 * time.Second)
	for {
		if _, err := os.Stat(gate); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("gate timeout")
		}
		time.Sleep(10 * time.Millisecond)
	}
	s, err := Open(os.Getenv("SCAVIUM_3898_DB"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	hash := common.HexToHash(os.Getenv("SCAVIUM_3898_HASH"))
	header := &types.Header{Number: big.NewInt(100), Extra: []byte("3895")}
	rpc := &reconciliationRPC86{chainID: 31337, height: 110, header: header, receipt: &types.Receipt{TxHash: hash, BlockNumber: big.NewInt(100), BlockHash: header.Hash(), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	// The underlying acquisition already retries BUSY on fresh transactions,
	// but deliberately has a short fixed retry ceiling for operational use.
	// This four-process stress test uses an explicit bounded caller retry when
	// SQLite remains busy; stale ownership, barriers and corruption are *never*
	// retried. Whichever process wins is still the only permitted resolver.
	acquireCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	var fence *ReconciliationFence
	for {
		fence, err = s.AcquireReconciliationFence(acquireCtx, "operator-3898-"+os.Getenv("SCAVIUM_3898_RUN"), time.Minute)
		if err == nil {
			break
		}
		if strings.Contains(err.Error(), "already held") {
			fmt.Println("RESOLVED_3898=0")
			return
		}
		if !isSQLiteBusyReservation(err) {
			t.Fatal(err)
		}
		if acquireCtx.Err() != nil {
			t.Fatalf("acquire fence remained busy until deadline: %v", err)
		}
		timer := time.NewTimer(30 * time.Millisecond)
		select {
		case <-acquireCtx.Done():
			timer.Stop()
			t.Fatalf("acquire fence timed out under SQLite contention: %v", err)
		case <-timer.C:
		}
	}
	summary, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpc, 3, *fence, 1)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.ReleaseReconciliationFence(ctx, *fence); err != nil {
		t.Fatal(err)
	}
	if rpc.sends != 0 {
		t.Fatalf("unexpected broadcast: %d", rpc.sends)
	}
	fmt.Printf("RESOLVED_3898=%d\n", summary.Resolved)
}
