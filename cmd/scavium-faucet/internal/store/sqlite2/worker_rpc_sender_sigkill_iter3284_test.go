package sqlite

import (
	"context"
	"math/big"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/rpc"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter3284: child uses the production HTTP client and sender, not a synthetic
// SendTransaction implementation. The parent kills it only after the HTTP
// server has observed the signed payload and its durable journal/barrier.
func TestWorker3284HTTPSenderChild(t *testing.T) {
	if os.Getenv("SCAVIUM_3284_CHILD") != "yes" {
		return
	}
	ctx := context.Background()
	s, err := Open(os.Getenv("SCAVIUM_3284_DB"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	client, err := chain.NewClient(ctx, os.Getenv("SCAVIUM_3284_RPC"))
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	signer := signer2983{}
	sender := chain.NewEthSender(client, signer, 31337, chain.GasPolicy{})
	sender.SetJournal(s)
	sender.RequireDurableLiveSafety()
	_, err = sender.Send(ctx, domain.Claim{ID: os.Getenv("SCAVIUM_3284_CLAIM"), Address: signer.Address(), AmountWei: big.NewInt(1_000_000_000_000_000_000), Status: domain.ClaimStatusQueued})
	t.Fatalf("sender unexpectedly returned before SIGKILL: %v", err)
}

type blockingRPC3284 struct {
	*rpc2983
	entered chan struct{}
	unblock chan struct{}
}

func (r *blockingRPC3284) SendRawTransaction(ctx context.Context, raw string) (*common.Hash, error) {
	hash, err := r.rpc2983.SendRawTransaction(ctx, raw)
	if err != nil {
		return nil, err
	}
	close(r.entered)
	select {
	case <-r.unblock:
		return hash, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func TestWorker3284SIGKILLHTTPSenderAndMultiprocessRecovery(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("requires Linux SIGKILL")
	}
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "sender-http-crash.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	const claim = "sender-http-crash-3284"
	signer := signer2983{}
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,token_id,token_decimals,amount_wei,status,created_at,updated_at) VALUES(?,?,'',0,'1000000000000000000','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, claim, signer.Address().Hex()); err != nil {
		t.Fatal(err)
	}
	service := &blockingRPC3284{rpc2983: &rpc2983{store: s, claim: claim}, entered: make(chan struct{}), unblock: make(chan struct{})}
	server := rpc.NewServer()
	if err := server.RegisterName("eth", service); err != nil {
		t.Fatal(err)
	}
	httpServer := httptest.NewServer(server)
	defer httpServer.Close()
	child := exec.Command(os.Args[0], "-test.run=^TestWorker3284HTTPSenderChild$", "-test.timeout=20s")
	child.Env = append(os.Environ(), "SCAVIUM_3284_CHILD=yes", "SCAVIUM_3284_DB="+path, "SCAVIUM_3284_RPC="+httpServer.URL, "SCAVIUM_3284_CLAIM="+claim)
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	exited := false
	defer func() {
		close(service.unblock)
		if !exited {
			_ = child.Process.Kill()
			_ = child.Wait()
		}
	}()
	select {
	case <-service.entered:
	case <-time.After(12 * time.Second):
		t.Fatal("sender never reached durable HTTP RPC boundary")
	}
	if err := child.Process.Signal(syscall.SIGKILL); err != nil {
		t.Fatal(err)
	}
	err = child.Wait()
	exited = true
	exit, ok := err.(*exec.ExitError)
	if !ok || !exit.ProcessState.Sys().(syscall.WaitStatus).Signaled() || exit.ProcessState.Sys().(syscall.WaitStatus).Signal() != syscall.SIGKILL {
		t.Fatalf("sender did not die from SIGKILL: %v", err)
	}
	// The HTTP request reached the server; no RPC result was delivered to the
	// sender. The durable journal and barrier must survive process death.
	var hash string
	var raw []byte
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash,signed_tx FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&hash, &raw); err != nil {
		t.Fatal(err)
	}
	var tx types.Transaction
	if err := tx.UnmarshalBinary(raw); err != nil || tx.Hash().Hex() != hash {
		t.Fatalf("journal mismatch: %v %s", err, hash)
	}
	var barrier, confirmed int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight WHERE claim_id=?`, claim).Scan(&barrier); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&confirmed); err != nil {
		t.Fatal(err)
	}
	if barrier != 1 || confirmed != 0 {
		t.Fatalf("post-kill barrier=%d ACK=%d", barrier, confirmed)
	}
	// Iter3285: observe the crash state from a newly opened SQLite handle,
	// not merely from the parent server's existing connection.
	fresh, openErr := Open(path)
	if openErr != nil {
		t.Fatal(openErr)
	}
	var state string
	var pending int
	stateErr := fresh.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&state)
	pendingErr := fresh.db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&pending)
	closeErr := fresh.Close()
	if stateErr != nil || pendingErr != nil || closeErr != nil || state != "sending" || pending != 1 {
		t.Fatalf("fresh connection after SIGKILL: state=%q pending=%d errors=%v/%v/%v", state, pending, stateErr, pendingErr, closeErr)
	}
	// Recovery processes use independent SQLite connections and the existing
	// generation-fenced reconciliation path. Missing evidence cannot ACK.
	recoverChild := func(owner, mode string) (string, error) {
		cmd := exec.Command(os.Args[0], "-test.run=^TestWorker3272RecoveryChild$", "-test.timeout=20s")
		cmd.Env = append(os.Environ(), "SCAVIUM_3272_CHILD=yes", "SCAVIUM_3272_DB="+path, "SCAVIUM_3272_CLAIM="+claim, "SCAVIUM_3272_HASH="+hash, "SCAVIUM_3272_OWNER="+owner, "SCAVIUM_3272_MODE="+mode)
		b, e := cmd.CombinedOutput()
		return string(b), e
	}
	out, err := recoverChild("missing", "missing")
	if err != nil || !(strings.Contains(out, "RECOVERED=0") || strings.Contains(out, "FENCE_BUSY")) {
		t.Fatalf("missing evidence: %v %s", err, out)
	}
	// A crash leaves a live broadcast barrier. Only verified canonical chain
	// evidence is allowed to transfer authority to the reconciliation operator.
	header := &types.Header{Number: big.NewInt(100), Extra: []byte("3272-multiprocess-canonical")}
	receipt := &types.Receipt{TxHash: common.HexToHash(hash), BlockNumber: big.NewInt(100), BlockHash: header.Hash(), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}
	// Iter3286: a missing receipt must not release the durable barrier.
	if err := s.ReleaseVerifiedBroadcastBarrier2705(ctx, chainReader2703{header: header, head: 105}, 3); err == nil {
		t.Fatal("missing canonical receipt released crash barrier")
	}
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight WHERE claim_id=?`, claim).Scan(&barrier); err != nil || barrier != 1 {
		t.Fatalf("missing evidence changed barrier: %d %v", barrier, err)
	}
	if err := s.ReleaseVerifiedBroadcastBarrier2705(ctx, chainReader2703{receipt: receipt, header: header, head: 105}, 3); err != nil {
		t.Fatalf("canonical barrier release: %v", err)
	}
	// With the barrier released, missing evidence still must not ACK.
	out, err = recoverChild("post-release-missing", "missing")
	if err != nil || !strings.Contains(out, "RECOVERED=0") {
		t.Fatalf("post-release missing evidence: %v %s", err, out)
	}
	// Iter3288: negative evidence must remain non-committing even after
	// the RPC barrier has been released and an independent process owns
	// the reconciliation lease. The journal must remain available for
	// the subsequent canonical successor; errors are not an ACK.
	for _, mode := range []string{"immature", "reverted", "noncanonical"} {
		out, runErr := recoverChild("post-release-"+mode, mode)
		expected := "RECOVERED=0"
		if mode == "noncanonical" {
			expected = "REJECTED_NONCANONICAL"
		}
		if runErr != nil || !strings.Contains(out, expected) {
			t.Fatalf("post-release %s: %v %s", mode, runErr, out)
		}
		inspect, openErr := Open(path)
		if openErr != nil {
			t.Fatal(openErr)
		}
		var currentStatus string
		var pendingCount, ackCount int
		statusErr := inspect.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&currentStatus)
		pendingErr := inspect.db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&pendingCount)
		ackErr := inspect.db.QueryRowContext(ctx, `SELECT count(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&ackCount)
		closeErr := inspect.Close()
		if statusErr != nil || pendingErr != nil || ackErr != nil || closeErr != nil || currentStatus != "sending" || pendingCount != 1 || ackCount != 0 {
			t.Fatalf("post-release %s changed durable state: status=%q pending=%d ACK=%d errors=%v/%v/%v/%v", mode, currentStatus, pendingCount, ackCount, statusErr, pendingErr, ackErr, closeErr)
		}
	}
	// The independent child uses the identical canonical header and receipt.
	out, err = recoverChild("canonical", "canonical")
	if err != nil || !strings.Contains(out, "RECOVERED=1") {
		t.Fatalf("canonical successor: %v %s", err, out)
	}
	out, err = recoverChild("after-ack", "canonical")
	if err != nil || !strings.Contains(out, "RECOVERED=0") {
		t.Fatalf("duplicate ACK successor: %v %s", err, out)
	}
	// Iter3291: multiple new OS processes after the durable ACK must
	// remain idempotent; a recovered payout cannot be reconciled twice.
	for i := 0; i < 3; i++ {
		out, runErr := recoverChild("after-ack-repeat-"+string(rune('a'+i)), "canonical")
		if runErr != nil || !strings.Contains(out, "RECOVERED=0") {
			t.Fatalf("post-ACK successor %d: %v %s", i, runErr, out)
		}
	}
	var status string
	var resolved, acks int
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NOT NULL`, claim).Scan(&resolved); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&acks); err != nil {
		t.Fatal(err)
	}
	// Iter3289: a third independent SQLite connection must observe the
	// durable ACK and resolved journal after the confirming child exits.
	// This distinguishes a committed recovery from an in-memory result.
	verified, verifyOpenErr := Open(path)
	if verifyOpenErr != nil {
		t.Fatal(verifyOpenErr)
	}
	var verifiedStatus string
	var verifiedPending, verifiedResolved, verifiedACK int
	verifyStatusErr := verified.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&verifiedStatus)
	verifyPendingErr := verified.db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&verifiedPending)
	verifyResolvedErr := verified.db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NOT NULL`, claim).Scan(&verifiedResolved)
	verifyACKErr := verified.db.QueryRowContext(ctx, `SELECT count(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&verifiedACK)
	verifyCloseErr := verified.Close()
	if verifyStatusErr != nil || verifyPendingErr != nil || verifyResolvedErr != nil || verifyACKErr != nil || verifyCloseErr != nil || verifiedStatus != "confirmed" || verifiedPending != 0 || verifiedResolved != 1 || verifiedACK != 1 {
		t.Fatalf("durable post-ACK state=%q pending=%d resolved=%d ACK=%d errors=%v/%v/%v/%v/%v", verifiedStatus, verifiedPending, verifiedResolved, verifiedACK, verifyStatusErr, verifyPendingErr, verifyResolvedErr, verifyACKErr, verifyCloseErr)
	}
	service.mu.Lock()
	calls := service.calls
	service.mu.Unlock()
	if status != "confirmed" || resolved != 1 || acks != 1 || calls != 1 {
		t.Fatalf("status=%s resolved=%d ACK=%d HTTP sends=%d", status, resolved, acks, calls)
	}
}
