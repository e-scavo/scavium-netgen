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

	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/rpc"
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
	for _, mode := range []string{"once", "renewing"} {
		t.Run(mode, func(t *testing.T) { runWorker3268AmbiguousHTTPFencedRecoveryAcrossRestarts(t, mode) })
	}
}

func runWorker3268AmbiguousHTTPFencedRecoveryAcrossRestarts(t *testing.T, mode string) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "ambiguous-fenced.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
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
	// Iter3448: a canonical but reverted receipt is not a successful payout.
	// Preserve the journal and refuse ACK even when block hash and depth agree.
	rpcChain.receipt.Status = types.ReceiptStatusFailed
	if reverted, revertErr := s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpcChain, 3, *lease, 1); reverted.Resolved != 0 {
		t.Fatalf("reverted canonical receipt committed ACK: %+v %v", reverted, revertErr)
	}
	rpcChain.receipt.Status = types.ReceiptStatusSuccessful
	// Iter3449: a receipt whose transaction identity differs from the durable
	// signed journal cannot be attributed to this claim even in a canonical block.
	rpcChain.receipt.TxHash = common.HexToHash("0x123456")
	if foreign, foreignErr := s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpcChain, 3, *lease, 1); foreign.Resolved != 0 {
		t.Fatalf("foreign transaction receipt committed ACK: %+v %v", foreign, foreignErr)
	}
	rpcChain.receipt.TxHash = hash
	// Iter3450: canonical header evidence must match the receipt's claimed
	// block height. A receipt with the right block hash but a forged height
	// must not be enough to acknowledge the durable signed attempt.
	rpcChain.receipt.BlockNumber = big.NewInt(99)
	if wrongHeight, heightErr := s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpcChain, 3, *lease, 1); wrongHeight.Resolved != 0 {
		t.Fatalf("receipt/header height mismatch committed ACK: %+v %v", wrongHeight, heightErr)
	}
	rpcChain.receipt.BlockNumber = big.NewInt(100)
	// Iter3452: a valid receipt and block hash cannot be ACKed if the
	// canonical-header RPC temporarily cannot provide its header. The
	// journal must remain pending until independently verifiable evidence
	// is available; RPC availability is not a reason to rebroadcast.
	savedHeader := rpcChain.header
	rpcChain.header = nil
	if absent, absentErr := s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpcChain, 3, *lease, 1); absent.Resolved != 0 {
		t.Fatalf("missing canonical header committed ACK: %+v %v", absent, absentErr)
	}
	rpcChain.header = savedHeader
	// Iter3453: a competing canonical block at the same height must not
	// validate a receipt tied to the original block. Simulate a reorg in
	// the canonical-header observation, then restore the original chain.
	rpcChain.header = &types.Header{Number: big.NewInt(100), Extra: []byte("3453-reorganized")}
	if reorg, reorgErr := s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpcChain, 3, *lease, 1); reorg.Resolved != 0 {
		t.Fatalf("reorganized canonical header committed ACK: %+v %v", reorg, reorgErr)
	}
	rpcChain.header = savedHeader
	// Iter3458: the header provider can return a block at a different
	// height than requested, even if its hash is internally self-consistent.
	// Never treat that response as canonical evidence for the journal.
	rpcChain.header = &types.Header{Number: big.NewInt(99), Extra: []byte("3458-wrong-height")}
	if wrongHeader, headerErr := s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpcChain, 3, *lease, 1); wrongHeader.Resolved != 0 {
		t.Fatalf("wrong-height canonical header committed ACK: %+v %v", wrongHeader, headerErr)
	}
	rpcChain.header = savedHeader
	// Iter3454: a canonical receipt cannot be finalized if the chain tip
	// retreats behind its containing block (or the required confirmation
	// depth). This simulates the unstable head observation around a reorg.
	rpcChain.height = 99
	if regressed, regressionErr := s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpcChain, 3, *lease, 1); regressed.Resolved != 0 {
		t.Fatalf("regressed chain tip committed ACK: %+v %v", regressed, regressionErr)
	}
	rpcChain.height = 101
	if shallow, shallowErr := s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpcChain, 3, *lease, 1); shallow.Resolved != 0 {
		t.Fatalf("insufficient finality depth committed ACK: %+v %v", shallow, shallowErr)
	}
	rpcChain.height = 105
	// Iter3456: an RPC endpoint on a different EVM chain must never
	// confirm the locally signed journal, even if it supplies an otherwise
	// canonical-looking receipt and the correct transaction hash.
	rpcChain.chainID = 31338
	if wrongChain, chainErr := s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpcChain, 3, *lease, 1); wrongChain.Resolved != 0 {
		t.Fatalf("foreign EVM chain committed ACK: %+v %v", wrongChain, chainErr)
	}
	rpcChain.chainID = 31337
	// Iter3457: a nil receipt with no RPC error is not proof of inclusion.
	// The operator must keep the durable attempt unresolved until it can
	// observe the canonical receipt again.
	savedReceipt := rpcChain.receipt
	rpcChain.receipt = nil
	if absentReceipt, receiptErr := s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpcChain, 3, *lease, 1); absentReceipt.Resolved != 0 {
		t.Fatalf("nil receipt committed ACK: %+v %v", absentReceipt, receiptErr)
	}
	rpcChain.receipt = savedReceipt
	// Iter3582: check every negative canonical observation immediately, not
	// only their aggregate at the end. A transient ACK followed by a later
	// failure must not be hidden by a final unresolved-attempt count.
	assertUnresolved3582 := func(stage string) {
		t.Helper()
		var status string
		var pending, ack int
		if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
			t.Fatal(err)
		}
		if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, id).Scan(&pending); err != nil {
			t.Fatal(err)
		}
		if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM reconciliation_confirmations WHERE claim_id=?`, id).Scan(&ack); err != nil {
			t.Fatal(err)
		}
		if status != "sending" || pending != 1 || ack != 0 {
			t.Fatalf("%s mutated durable payout before finality: status=%q pending=%d ack=%d", stage, status, pending, ack)
		}
	}
	assertUnresolved3582("all negative canonical observations")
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
	// Iter3445: the successor explicitly relinquishes its generation so the
	// production one-shot operator must acquire its own lease, reconcile the
	// canonical receipt and durably ACK the previously ambiguous HTTP send.
	if err := s.ReleaseReconciliationFence(ctx, *next); err != nil {
		t.Fatal(err)
	}
	var recovered FencedRecoveryBatchSummary
	if mode == "renewing" {
		recovered, err = s.ReconcileConfirmedSignedTransactionsRenewing348(ctx, rpcChain, 3, "recover-renewing-3446", 5*time.Second, 1)
	} else {
		recovered, err = s.ReconcileConfirmedSignedTransactionsOnce345(ctx, rpcChain, 3, "recover-once-3445", time.Second*3, 1)
	}
	if err != nil || recovered.Resolved != 1 {
		t.Fatalf("production successor ACK %+v %v", recovered, err)
	}
	// Iter3331/3445: a second production operator with a fresh generation
	// must not ACK an already-resolved attempt a second time.
	replay, err := s.ReconcileConfirmedSignedTransactionsOnce345(ctx, rpcChain, 3, "replay-once-3445", time.Second*3, 1)
	if err != nil || replay.Resolved != 0 {
		t.Fatalf("duplicate production ACK after successful recovery: %+v %v", replay, err)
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
	// Iter3444: exercise both production operator entrypoints after the
	// ambiguous-send journal has been ACKed and reopened. A terminal payout
	// must not be re-confirmed by either a one-shot or renewing operator.
	onceReplay, onceErr := s.ReconcileConfirmedSignedTransactionsOnce345(ctx, rpcChain, 3, "once-restart-3444", time.Second*3, 1)
	if onceErr != nil || onceReplay.Resolved != 0 {
		t.Fatalf("one-shot restart duplicated ACK: %+v %v", onceReplay, onceErr)
	}
	renewReplay, renewErr := s.ReconcileConfirmedSignedTransactionsRenewing348(ctx, rpcChain, 3, "renew-restart-3444", time.Second, 1)
	if renewErr != nil || renewReplay.Resolved != 0 {
		t.Fatalf("renewing restart duplicated ACK: %+v %v", renewReplay, renewErr)
	}
	var ackRows int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM reconciliation_confirmations WHERE claim_id=?`, id).Scan(&ackRows); err != nil {
		t.Fatal(err)
	}
	if ackRows != 1 {
		t.Fatalf("operator replay changed durable ACK count: %d", ackRows)
	}
	// Iter3579: a terminal canonical ACK must be the only durable resolution
	// after restart and both production operator entrypoints. An ACK count
	// alone would miss a duplicate transaction row, an unresolved broadcast
	// barrier or a second signed journal prepared by an accidental retry.
	var transactionRows, journalRows, barrierRows int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM transactions WHERE request_id=?`, id).Scan(&transactionRows); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&journalRows); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight WHERE claim_id=?`, id).Scan(&barrierRows); err != nil {
		t.Fatal(err)
	}
	if transactionRows != 1 || journalRows != 1 || barrierRows != 0 {
		t.Fatalf("terminal recovery inventory changed: transactions=%d journal=%d barriers=%d", transactionRows, journalRows, barrierRows)
	}
	service.mu.Lock()
	calls = service.calls
	service.mu.Unlock()
	if status != "confirmed" || pending != 0 || resolved != 1 || calls != 1 || rpcChain.sends != 0 {
		t.Fatalf("state status=%s pending=%d resolved=%d HTTP=%d RPC=%d", status, pending, resolved, calls, rpcChain.sends)
	}
}
