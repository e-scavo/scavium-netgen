package sqlite

import (
	"bufio"
	"context"
	"fmt"
	"math/big"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// The child holds a real uncommitted SQLite write transaction until the parent
// forcibly kills the process. This exercises OS termination, not os.Exit.
func TestFence1085HeldWriteChild(t *testing.T) {
	if os.Getenv("SCAVIUM_1085_CHILD") != "yes" {
		return
	}
	s, err := Open(os.Getenv("SCAVIUM_1085_DB"))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if _, err = s.AcquireReconciliationFence(ctx, "killed-writer-1085", time.Minute); err != nil {
		t.Fatal(err)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	id := os.Getenv("SCAVIUM_1085_CLAIM")
	res, err := tx.ExecContext(ctx, `UPDATE requests SET status='confirmed' WHERE id=? AND status='sending'`, id)
	if err != nil {
		t.Fatal(err)
	}
	n, err := res.RowsAffected()
	if err != nil || n != 1 {
		t.Fatalf("rows=%d err=%v", n, err)
	}
	fmt.Println("FENCE1085_WRITE_HELD")
	os.Stdout.Sync()
	// Parent must kill us; never commit or release the transaction.
	select {}
}

func killHeldWriter1085(t *testing.T, path, id string) {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^TestFence1085HeldWriteChild$", "-test.v")
	cmd.Env = append(os.Environ(), "SCAVIUM_1085_CHILD=yes", "SCAVIUM_1085_DB="+path, "SCAVIUM_1085_CLAIM="+id)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err = cmd.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		scan := bufio.NewScanner(stdout)
		for scan.Scan() {
			if strings.Contains(scan.Text(), "FENCE1085_WRITE_HELD") {
				done <- nil
				return
			}
		}
		done <- fmt.Errorf("child never acquired write lock: %v", scan.Err())
	}()
	select {
	case err = <-done:
		if err != nil {
			cmd.Process.Kill()
			cmd.Wait()
			t.Fatal(err)
		}
	case <-time.After(12 * time.Second):
		cmd.Process.Kill()
		cmd.Wait()
		t.Fatal("child did not hold transaction")
	}
	if err = cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	if err = cmd.Wait(); err == nil {
		t.Fatal("expected killed child")
	}
}

func setupKilledWriter1085(t *testing.T) (string, string) {
	t.Helper()
	s, id := setupSendingRPC235(t)
	var path string
	if err := s.db.QueryRow(`SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	s.Close()
	killHeldWriter1085(t, path, id)
	return path, id
}

func resolveAfterKill1085(t *testing.T, s *Store, id string, token ReconciliationFence) {
	t.Helper()
	var hash string
	if err := s.db.QueryRow(`SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	rpc := &reconciliationRPC86{chainID: 31337, height: 110, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	if err := s.InspectRecordAndResolveConfirmedFenced(context.Background(), rpc, id, 3, token); err != nil {
		t.Fatal(err)
	}
	if rpc.sends != 0 {
		t.Fatal("unexpected retransmission")
	}
	assertSingleConfirmation1076(t, s, id)
}

func TestFence1085SIGKILLRollsBackWriteAndRecovers(t *testing.T) {
	path, id := setupKilledWriter1085(t)
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	assertPendingWithoutProof320(t, s, id)
	var count int
	if err = s.db.QueryRow(`SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NOT NULL`, id).Scan(&count); err != nil || count != 0 {
		t.Fatalf("partial journal=%d %v", count, err)
	}
	if _, err = s.AcquireReconciliationFence(ctx, "premature-1085", time.Minute); err == nil {
		t.Fatal("unexpired lease stolen")
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	token, err := s.AcquireReconciliationFence(ctx, "successor-1085", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	resolveAfterKill1085(t, s, id, *token)
}

// Iter1086: after a real SIGKILL inside a write transaction, competing
// independent connections must elect only one successor and one resolution.
func TestFence1086SIGKILLConcurrentSuccessors(t *testing.T) {
	path, id := setupKilledWriter1085(t)
	seed, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer seed.Close()
	ctx := context.Background()
	assertPendingWithoutProof320(t, seed, id)
	if _, err = seed.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	const contenders = 5
	type result struct {
		token *ReconciliationFence
		err   error
	}
	out := make(chan result, contenders)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < contenders; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			s, err := Open(path)
			if err != nil {
				out <- result{err: err}
				return
			}
			defer s.Close()
			<-start
			tok, err := s.AcquireReconciliationFence(ctx, fmt.Sprintf("killed-successor-1086-%d", i), time.Minute)
			out <- result{tok, err}
		}(i)
	}
	close(start)
	wg.Wait()
	close(out)
	var winner *ReconciliationFence
	wins := 0
	for r := range out {
		if r.err == nil {
			wins++
			winner = r.token
		}
	}
	if wins != 1 {
		t.Fatalf("expected one winner, got %d", wins)
	}
	resolveAfterKill1085(t, seed, id, *winner)
}
