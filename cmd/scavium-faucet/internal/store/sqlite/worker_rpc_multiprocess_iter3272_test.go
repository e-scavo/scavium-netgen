package sqlite

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/rpc"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter3272: a recovery operator runs in a separate OS process, opening its
// own SQLite connection after the sender has experienced ambiguous HTTP RPC.
// This helper is deliberately isolated from the parent's Go memory and lease.
func TestWorker3272RecoveryChild(t *testing.T) {
	if os.Getenv("SCAVIUM_3272_CHILD") != "yes" {
		return
	}
	ctx := context.Background()
	path, claim, hash := os.Getenv("SCAVIUM_3272_DB"), os.Getenv("SCAVIUM_3272_CLAIM"), common.HexToHash(os.Getenv("SCAVIUM_3272_HASH"))
	if path == "" || claim == "" || hash == (common.Hash{}) {
		t.Fatal("invalid child fixture")
	}
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	mode := os.Getenv("SCAVIUM_3272_MODE")
	ttl := 20 * time.Second
	if strings.HasPrefix(mode, "kill-") {
		ttl = 2 * time.Second
	}
	lease, err := s.AcquireReconciliationFence(ctx, "child-"+os.Getenv("SCAVIUM_3272_OWNER"), ttl)
	if err != nil { // Competing processes may correctly lose the exclusive lease.
		fmt.Println("FENCE_BUSY")
		return
	}
	defer func() { _ = s.ReleaseReconciliationFence(ctx, *lease) }()
	header := &types.Header{Number: big.NewInt(100), Extra: []byte("3272-multiprocess-canonical")}
	client := &reconciliationRPC86{chainID: 31337, height: 105, header: header}
	if mode == "missing" {
		client.receiptErr = ethereum.NotFound
	} else {
		client.receipt = &types.Receipt{TxHash: hash, BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}
		switch mode {
		case "immature":
			client.height = 101
		case "reverted":
			client.receipt.Status = types.ReceiptStatusFailed
		case "noncanonical":
			client.receipt.BlockHash = common.HexToHash("0xdeadbeef")
		}
	}
	// Iter3279: kill the actual OS process inside the receipt/header RPC
	// boundary, after acquiring a durable fencing lease. The parent must
	// observe a SIGKILL, never a normal exit or a synthetic RPC error.
	var rpcClient chain.ChainClient = client
	if mode == "kill-receipt" || mode == "kill-header" {
		crash := &takeoverReceiptRPC3256{reconciliationRPC86: client}
		stop := func() error {
			fmt.Println("RPC_BOUNDARY_REACHED")
			_ = os.Stdout.Sync()
			return syscall.Kill(os.Getpid(), syscall.SIGKILL)
		}
		if mode == "kill-receipt" {
			crash.onReceipt = stop
		} else {
			crash.onHeader = stop
		}
		rpcClient = crash
	}
	result, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpcClient, 3, *lease, 1)
	if mode == "noncanonical" && err != nil {
		fmt.Println("REJECTED_NONCANONICAL")
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	if client.sends != 0 {
		t.Fatal("operator retransmitted signed transaction")
	}
	if mode != "canonical" {
		if result.Resolved != 0 {
			t.Fatalf("missing receipt ACK: %+v", result)
		}
	} else if result.Resolved > 1 {
		t.Fatalf("duplicate resolution: %+v", result)
	}
	fmt.Printf("RECOVERED=%d\n", result.Resolved)
}

// Iter3273: real HTTP ambiguous broadcast -> durable journal -> independent
// child process with missing evidence -> concurrent independent child processes
// with canonical evidence -> exactly one durable ACK and zero rebroadcasts.
func TestWorker3272AmbiguousHTTPRecoveryAcrossProcesses(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "multiprocess-rpc.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	const claimID = "multiprocess-rpc-3272"
	signer := signer2983{}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,token_id,token_decimals,amount_wei,status,created_at,updated_at) VALUES(?,?,'',0,'1000000000000000000','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, claimID, signer.Address().Hex()); err != nil {
		t.Fatal(err)
	}
	service := &rpc2983{store: s, claim: claimID, fail: true}
	server := rpc.NewServer()
	if err := server.RegisterName("eth", service); err != nil {
		t.Fatal(err)
	}
	httpServer := httptest.NewServer(server)
	defer httpServer.Close()
	client, err := chain.NewClient(ctx, httpServer.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	sender := chain.NewEthSender(client, signer, 31337, chain.GasPolicy{})
	sender.SetJournal(s)
	sender.RequireDurableLiveSafety()
	if _, err := sender.Send(ctx, domain.Claim{ID: claimID, Address: signer.Address(), AmountWei: big.NewInt(1_000_000_000_000_000_000), Status: domain.ClaimStatusQueued}); err == nil {
		t.Fatal("expected ambiguous RPC")
	}
	service.mu.Lock()
	hash, calls := service.hash, service.calls
	service.mu.Unlock()
	if hash == (common.Hash{}) || calls != 1 {
		t.Fatalf("HTTP calls=%d hash=%s", calls, hash)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	child := func(owner, mode string) (string, error) {
		cmd := exec.Command(os.Args[0], "-test.run=^TestWorker3272RecoveryChild$", "-test.timeout=30s")
		cmd.Env = append(os.Environ(), "SCAVIUM_3272_CHILD=yes", "SCAVIUM_3272_DB="+path, "SCAVIUM_3272_CLAIM="+claimID, "SCAVIUM_3272_HASH="+hash.Hex(), "SCAVIUM_3272_OWNER="+owner, "SCAVIUM_3272_MODE="+mode)
		b, err := cmd.CombinedOutput()
		return string(b), err
	}
	// Iter3276: each negative chain observation is produced by a distinct
	// OS process; none may commit an ACK or consume the durable journal.
	for _, mode := range []string{"missing", "immature", "reverted", "noncanonical"} {
		output, err := child(mode, mode)
		expected := "RECOVERED=0"
		if mode == "noncanonical" {
			expected = "REJECTED_NONCANONICAL"
		}
		if err != nil || !strings.Contains(output, expected) {
			t.Fatalf("%s child: %v %s", mode, err, output)
		}
	}
	// Iter3279-3281: a separate reconciler is killed *inside* the RPC
	// boundary, while owning the SQLite fence. A subsequent process must
	// recover the durable journal without a duplicate broadcast or ACK.
	if runtime.GOOS != "windows" {
		for _, boundary := range []string{"kill-receipt", "kill-header"} {
			out, crashErr := child(boundary, boundary)
			var exit *exec.ExitError
			if !errors.As(crashErr, &exit) || !exit.ProcessState.Sys().(syscall.WaitStatus).Signaled() || exit.ProcessState.Sys().(syscall.WaitStatus).Signal() != syscall.SIGKILL || !strings.Contains(out, "RPC_BOUNDARY_REACHED") {
				t.Fatalf("%s did not crash at RPC boundary: %v %s", boundary, crashErr, out)
			}
			// Lease expiry is deliberate: killing a process cannot run its
			// deferred ReleaseReconciliationFence cleanup.
			time.Sleep(2200 * time.Millisecond)
			// Iter3282: verify durable state from a fresh SQLite connection
			// before any successor attempts reconciliation.
			inspect, openErr := Open(path)
			if openErr != nil {
				t.Fatal(openErr)
			}
			var state string
			var unresolved, ackCount int
			stateErr := inspect.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claimID).Scan(&state)
			pendingErr := inspect.db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claimID).Scan(&unresolved)
			ackErr := inspect.db.QueryRowContext(ctx, `SELECT count(*) FROM reconciliation_confirmations WHERE claim_id=?`, claimID).Scan(&ackCount)
			closeErr := inspect.Close()
			if stateErr != nil || pendingErr != nil || ackErr != nil || closeErr != nil || state != "sending" || unresolved != 1 || ackCount != 0 {
				t.Fatalf("%s crash mutated durable state: status=%q pending=%d ACK=%d errors=%v/%v/%v/%v", boundary, state, unresolved, ackCount, stateErr, pendingErr, ackErr, closeErr)
			}
			probe, probeErr := child("post-"+boundary, "missing")
			if probeErr != nil || !strings.Contains(probe, "RECOVERED=0") {
				t.Fatalf("%s post-crash recovery: %v %s", boundary, probeErr, probe)
			}
		}
	}
	// Iter3274: validate the missing-receipt child persisted no ACK across its
	// process exit, then launch independent OS processes against the same DB.
	check, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	var status string
	var pending int
	if err := check.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claimID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if err := check.db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claimID).Scan(&pending); err != nil {
		t.Fatal(err)
	}
	if status != "sending" || pending != 1 {
		t.Fatalf("missing evidence mutated payout: %s %d", status, pending)
	}
	if err := check.Close(); err != nil {
		t.Fatal(err)
	}
	const n = 4
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			out, err := child(fmt.Sprintf("canonical-%d", i), "canonical")
			if err != nil || !(strings.Contains(out, "RECOVERED=") || strings.Contains(out, "FENCE_BUSY")) {
				t.Errorf("child %d: %v %s", i, err, out)
			}
		}(i)
	}
	wg.Wait()
	check, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer check.Close()
	var confirmed, resolved, confirmations, barrier int
	if err := check.db.QueryRowContext(ctx, `SELECT count(*) FROM requests WHERE id=? AND status='confirmed'`, claimID).Scan(&confirmed); err != nil {
		t.Fatal(err)
	}
	if err := check.db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NOT NULL`, claimID).Scan(&resolved); err != nil {
		t.Fatal(err)
	}
	if err := check.db.QueryRowContext(ctx, `SELECT count(*) FROM reconciliation_confirmations WHERE claim_id=?`, claimID).Scan(&confirmations); err != nil {
		t.Fatal(err)
	}
	if err := check.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight WHERE claim_id=?`, claimID).Scan(&barrier); err != nil {
		t.Fatal(err)
	}
	service.mu.Lock()
	calls = service.calls
	service.mu.Unlock()
	// Iter3275: a fresh process must observe the durable ACK and must not
	// resolve a second time, even when supplied the same canonical receipt.
	post, postErr := child("post-ack", "canonical")
	if postErr != nil || !strings.Contains(post, "RECOVERED=0") {
		t.Fatalf("post-ACK child: %v %s", postErr, post)
	}
	// Iter3333: after a durable ACK, independent new OS processes may all
	// attempt the same canonical recovery concurrently. Every successful
	// fence holder must observe an empty journal, and no new ACK is allowed.
	var replayWG sync.WaitGroup
	for i := 0; i < 4; i++ {
		replayWG.Add(1)
		go func(i int) {
			defer replayWG.Done()
			out, replayErr := child(fmt.Sprintf("post-ack-concurrent-%d", i), "canonical")
			if replayErr != nil || !(strings.Contains(out, "RECOVERED=0") || strings.Contains(out, "FENCE_BUSY")) {
				t.Errorf("post-ACK concurrent child %d: %v %s", i, replayErr, out)
			}
		}(i)
	}
	replayWG.Wait()
	// Iter3334: after a durable terminal ACK, later RPC observations may
	// disappear, become immature, revert, or disagree with canonical history.
	// None may reopen the resolved journal or downgrade the terminal claim.
	for _, mode := range []string{"missing", "immature", "reverted", "noncanonical"} {
		out, replayErr := child("post-ack-"+mode, mode)
		if replayErr != nil || !strings.Contains(out, "RECOVERED=0") {
			t.Fatalf("post-ACK %s observation changed terminal recovery: %v %s", mode, replayErr, out)
		}
	}
	var confirmationsAfterReplay, unresolvedAfterReplay int
	if err := check.db.QueryRowContext(ctx, `SELECT count(*) FROM reconciliation_confirmations WHERE claim_id=?`, claimID).Scan(&confirmationsAfterReplay); err != nil {
		t.Fatal(err)
	}
	if err := check.db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claimID).Scan(&unresolvedAfterReplay); err != nil {
		t.Fatal(err)
	}
	var statusAfterReplay string
	if err := check.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claimID).Scan(&statusAfterReplay); err != nil {
		t.Fatal(err)
	}
	if statusAfterReplay != "confirmed" {
		t.Fatalf("terminal claim status changed after post-ACK RPC anomalies: %s", statusAfterReplay)
	}
	// Iter3335: neither anomalous observations nor concurrent terminal
	// replays are allowed to send the signed payload over HTTP again.
	service.mu.Lock()
	callsAfterReplay := service.calls
	service.mu.Unlock()
	if callsAfterReplay != 1 {
		t.Fatalf("post-ACK replay retransmitted signed payload: HTTP calls=%d", callsAfterReplay)
	}
	if confirmationsAfterReplay != 1 || unresolvedAfterReplay != 0 {
		t.Fatalf("concurrent replay mutated ACK journal: confirmations=%d pending=%d", confirmationsAfterReplay, unresolvedAfterReplay)
	}
	if confirmed != 1 || resolved != 1 || confirmations != 1 || barrier != 0 || calls != 1 {
		t.Fatalf("confirmed=%d resolved=%d confirmations=%d barrier=%d HTTP=%d", confirmed, resolved, confirmations, barrier, calls)
	}
}
