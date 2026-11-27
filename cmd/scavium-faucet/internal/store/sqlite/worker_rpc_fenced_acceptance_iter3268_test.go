package sqlite

import (
	"context"
	"fmt"
	"math/big"
	"net/http/httptest"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/rpc"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter3337: pause a real reconciliation between its external receipt RPC and
// its SQLite commit. The callback has no access to the fencing token; the
// database must reject the stale generation after a successor takes over.
type blockedReceipt3337 struct {
	*reconciliationRPC86
	entered chan struct{}
	once    sync.Once
	resume  chan struct{}
}

func (r *blockedReceipt3337) TransactionReceipt(ctx context.Context, hash common.Hash) (*types.Receipt, error) {
	r.once.Do(func() { close(r.entered) })
	select {
	case <-r.resume:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	return r.reconciliationRPC86.TransactionReceipt(ctx, hash)
}

// Iter3268: exercise an ambiguous HTTP send through the production sender and
// recover exclusively under a generation-pinned reconciliation operator.
// This joins the two paths that older tests exercised independently.
func TestWorker3268AmbiguousHTTPFencedRecoveryAcrossRestarts(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "ambiguous-fenced.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	signer := signer2983{}
	const id = "ambiguous-fenced-3268"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,token_id,token_decimals,amount_wei,status,created_at,updated_at) VALUES(?,?,'',0,'1000000000000000000','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, signer.Address().Hex()); err != nil {
		t.Fatal(err)
	}
	service := &rpc2983{store: s, claim: id, fail: true}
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
	claim := domain.Claim{ID: id, Address: signer.Address(), AmountWei: big.NewInt(1_000_000_000_000_000_000), Status: domain.ClaimStatusQueued}
	if _, err := sender.Send(ctx, claim); err == nil {
		t.Fatal("ambiguous HTTP broadcast unexpectedly succeeded")
	}
	service.mu.Lock()
	hash, calls := service.hash, service.calls
	service.mu.Unlock()
	if hash == (common.Hash{}) || calls != 1 {
		t.Fatalf("initial send hash=%s calls=%d", hash, calls)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	rpcChain := &reconciliationRPC86{chainID: 31337, height: 105, receiptErr: ethereum.NotFound}
	lease, err := s.AcquireReconciliationFence(ctx, "operator-3268", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	first, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpcChain, 3, *lease, 1)
	if err != nil || first.Resolved != 0 {
		t.Fatalf("missing receipt %+v %v", first, err)
	}
	header := &types.Header{Number: big.NewInt(100), Extra: []byte("3268-canonical")}
	rpcChain.receiptErr = nil
	rpcChain.header = header
	rpcChain.receipt = &types.Receipt{TxHash: hash, BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}
	rpcChain.height = 101
	immature, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpcChain, 3, *lease, 1)
	if err != nil || immature.Resolved != 0 {
		t.Fatalf("immature %+v %v", immature, err)
	}
	rpcChain.height = 105
	rpcChain.receipt.BlockHash = common.HexToHash("0xdeadbeef")
	if result, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpcChain, 3, *lease, 1); err == nil && result.Resolved != 0 {
		t.Fatalf("noncanonical ACK %+v", result)
	}
	rpcChain.receipt.BlockHash = header.Hash()
	// Iter3269: all negative observations must leave the durable payout
	// unresolved before the original operator relinquishes its authority.
	var beforeStatus string
	var beforePending int
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&beforeStatus); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, id).Scan(&beforePending); err != nil {
		t.Fatal(err)
	}
	if beforeStatus != "sending" || beforePending != 1 {
		t.Fatalf("premature durable ACK status=%q pending=%d", beforeStatus, beforePending)
	}
	// Iter3338: cancellation while a receipt RPC is blocked must not write an
	// ACK or resolve the signed attempt. Unlike a stale generation, this
	// exercises a valid fence whose request context expires mid-flight.
	cancelledRPC := &blockedReceipt3337{reconciliationRPC86: rpcChain, entered: make(chan struct{}), resume: make(chan struct{})}
	cancelCtx, cancel := context.WithCancel(ctx)
	cancelOutcome := make(chan error, 1)
	go func() {
		result, callErr := s.ReconcileConfirmedSignedTransactionsFenced(cancelCtx, cancelledRPC, 3, *lease, 1)
		if callErr == nil || result.Resolved != 0 {
			cancelOutcome <- fmt.Errorf("cancelled receipt RPC committed ACK: %+v %v", result, callErr)
			return
		}
		cancelOutcome <- nil
	}()
	select {
	case <-cancelledRPC.entered:
	case <-time.After(10 * time.Second):
		cancel()
		t.Fatal("cancelled receipt RPC was not reached")
	}
	cancel()
	select {
	case err := <-cancelOutcome:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("cancelled RPC did not return")
	}
	var cancelledPending, cancelledACK int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, id).Scan(&cancelledPending); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM reconciliation_confirmations WHERE claim_id=?`, id).Scan(&cancelledACK); err != nil {
		t.Fatal(err)
	}
	if cancelledPending != 1 || cancelledACK != 0 {
		t.Fatalf("cancelled RPC changed durable state: pending=%d ACK=%d", cancelledPending, cancelledACK)
	}
	// Iter3339: a deadline, not just explicit cancellation, must abort the
	// same blocked RPC without committing a receipt or consuming the journal.
	deadlineRPC := &blockedReceipt3337{reconciliationRPC86: rpcChain, entered: make(chan struct{}), resume: make(chan struct{})}
	deadlineCtx, stopDeadline := context.WithTimeout(ctx, 20*time.Millisecond)
	defer stopDeadline()
	deadlineResult, deadlineErr := s.ReconcileConfirmedSignedTransactionsFenced(deadlineCtx, deadlineRPC, 3, *lease, 1)
	if deadlineErr == nil || deadlineResult.Resolved != 0 {
		t.Fatalf("deadline RPC committed ACK: %+v %v", deadlineResult, deadlineErr)
	}
	var deadlinePending, deadlineACK int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, id).Scan(&deadlinePending); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM reconciliation_confirmations WHERE claim_id=?`, id).Scan(&deadlineACK); err != nil {
		t.Fatal(err)
	}
	if deadlinePending != 1 || deadlineACK != 0 {
		t.Fatalf("deadline RPC changed durable state: pending=%d ACK=%d", deadlinePending, deadlineACK)
	}
	// Iter3337: the operator is actually blocked inside receipt RPC while
	// the original fencing generation is revoked and replaced.
	blocked := &blockedReceipt3337{reconciliationRPC86: rpcChain, entered: make(chan struct{}), resume: make(chan struct{})}
	outcome := make(chan error, 1)
	go func() {
		result, callErr := s.ReconcileConfirmedSignedTransactionsFenced(ctx, blocked, 3, *lease, 1)
		if callErr == nil || result.Resolved != 0 {
			outcome <- fmt.Errorf("stale RPC returned ACK: %+v %v", result, callErr)
			return
		}
		outcome <- nil
	}()
	select {
	case <-blocked.entered:
	case <-time.After(10 * time.Second):
		t.Fatal("receipt RPC was not reached")
	}
	if err := s.ReleaseReconciliationFence(ctx, *lease); err != nil {
		t.Fatal(err)
	}
	concurrentSuccessor, err := s.AcquireReconciliationFence(ctx, "successor-during-rpc-3337", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	close(blocked.resume)
	select {
	case err := <-outcome:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("stale operator did not finish")
	}
	var pendingDuringRPC, ackDuringRPC int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, id).Scan(&pendingDuringRPC); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM reconciliation_confirmations WHERE claim_id=?`, id).Scan(&ackDuringRPC); err != nil {
		t.Fatal(err)
	}
	if pendingDuringRPC != 1 || ackDuringRPC != 0 {
		t.Fatalf("RPC fence loss committed ACK: pending=%d ack=%d", pendingDuringRPC, ackDuringRPC)
	}
	if err := s.ReleaseReconciliationFence(ctx, *concurrentSuccessor); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpcChain, 3, *lease, 1); err == nil {
		t.Fatal("released generation produced ACK")
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	// Iter3270: a restart must not revive the released generation.
	if _, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpcChain, 3, *lease, 1); err == nil {
		t.Fatal("old generation revived after restart")
	}
	next, err := s.AcquireReconciliationFence(ctx, "successor-3268", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	// Iter3336: an operator that observed a canonical receipt before its
	// lease was released must not commit using the superseded generation,
	// even after a successor has acquired authority. This models the
	// observation-to-commit gap without treating RPC evidence as authority.
	stale, staleErr := s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpcChain, 3, *lease, 1)
	if staleErr == nil || stale.Resolved != 0 {
		t.Fatalf("superseded generation committed canonical ACK: %+v %v", stale, staleErr)
	}
	var stillSending string
	var stillUnresolved, prematureACK int
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&stillSending); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, id).Scan(&stillUnresolved); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM reconciliation_confirmations WHERE claim_id=?`, id).Scan(&prematureACK); err != nil {
		t.Fatal(err)
	}
	if stillSending != "sending" || stillUnresolved != 1 || prematureACK != 0 {
		t.Fatalf("stale operator mutated durable state: %s unresolved=%d ACK=%d", stillSending, stillUnresolved, prematureACK)
	}
	recovered, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpcChain, 3, *next, 1)
	if err != nil || recovered.Resolved != 1 {
		t.Fatalf("successor ACK %+v %v", recovered, err)
	}
	// Iter3331: replaying reconciliation with the same valid generation must
	// never ACK the already-resolved signed attempt a second time. This is
	// a production recovery invariant, not merely a count of RPC sends.
	replay, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpcChain, 3, *next, 1)
	if err != nil || replay.Resolved != 0 {
		t.Fatalf("duplicate ACK after successful recovery: %+v %v", replay, err)
	}
	if err := s.ReleaseReconciliationFence(ctx, *next); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	var status string
	var pending, resolved int
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, id).Scan(&pending); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NOT NULL`, id).Scan(&resolved); err != nil {
		t.Fatal(err)
	}
	// Iter3425-3427: bind the persisted canonical ACK to the exact raw
	// transaction sent over HTTP, its canonical block and confirmation height.
	// Counts alone would miss a wrong-hash ACK, a substituted block or an
	// accidentally accepted pre-finality observation after process restart.
	var ackHash, ackBlock string
	var ackHeight, ackConfirmations int64
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash,block_hash,block_number,confirmations FROM reconciliation_confirmations WHERE claim_id=?`, id).Scan(&ackHash, &ackBlock, &ackHeight, &ackConfirmations); err != nil {
		t.Fatal(err)
	}
	if ackHash != hash.Hex() || ackBlock != header.Hash().Hex() || ackHeight != 100 || ackConfirmations < 3 {
		t.Fatalf("persisted canonical ACK mismatch tx=%q block=%q height=%d confirmations=%d", ackHash, ackBlock, ackHeight, ackConfirmations)
	}
	var journalHash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&journalHash); err != nil {
		t.Fatal(err)
	}
	if journalHash != ackHash {
		t.Fatalf("ACK and durable journal disagree: ack=%q journal=%q", ackHash, journalHash)
	}
	// Iter3332: a brand-new operator after a process restart must also
	// observe a terminal ACK and refrain from re-resolving or rebroadcasting.
	terminalLease, err := s.AcquireReconciliationFence(ctx, "terminal-check-3332", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	terminalReplay, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpcChain, 3, *terminalLease, 1)
	if err != nil || terminalReplay.Resolved != 0 {
		t.Fatalf("restart replay produced duplicate ACK: %+v %v", terminalReplay, err)
	}
	if err := s.ReleaseReconciliationFence(ctx, *terminalLease); err != nil {
		t.Fatal(err)
	}
	service.mu.Lock()
	calls = service.calls
	service.mu.Unlock()
	if status != "confirmed" || pending != 0 || resolved != 1 || calls != 1 || rpcChain.sends != 0 {
		t.Fatalf("state status=%s pending=%d resolved=%d HTTP=%d RPC=%d", status, pending, resolved, calls, rpcChain.sends)
	}
}
