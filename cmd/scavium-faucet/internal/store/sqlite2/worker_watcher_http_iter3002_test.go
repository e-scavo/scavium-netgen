package sqlite

import (
	"context"
	"errors"
	"math/big"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/worker"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/rpc"
)

type fullRPC3002 struct {
	*rpc2983
	*watcherRPC2999
}

// Iter3002-3004: one durable SQLite claim crosses the real worker, signer,
// signed journal, HTTP JSON-RPC, ACK and watcher, including orphaned receipt,
// transport outage, restart and eventual canonical confirmation. No resend.
func TestFullCycle3002WorkerJournalAckWatcherReorgRestart(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "full-cycle.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	const id = "full-cycle-3002"
	signer := signer2983{}
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,token_id,token_decimals,amount_wei,status,created_at,updated_at) VALUES(?,?,'native',18,'1000000000000000000','queued','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, signer.Address().Hex()); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100), Difficulty: big.NewInt(0), GasLimit: 30000000}
	svc := &fullRPC3002{rpc2983: &rpc2983{store: s, claim: id}, watcherRPC2999: &watcherRPC2999{header: header, reorg: true}}
	rpcServer := rpc.NewServer()
	if err = rpcServer.RegisterName("eth", svc); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(rpcServer)
	defer server.Close()
	client, err := chain.NewClient(ctx, server.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	sender := chain.NewEthSender(client, signer, 31337, chain.GasPolicy{})
	sender.SetJournal(s)
	sender.RequireDurableLiveSafety()
	wc := worker.DefaultConfig()
	wc.PollInterval = 10 * time.Millisecond
	wc.BatchSize = 1
	w := worker.New(s, sender, wc, nil)
	// Iter3616: the full SQLite/HTTP durable-ACK path includes migrations,
	// signing and fsync. Give the worker enough wall-clock budget under
	// grouped shard load; retain the exact persisted-ACK assertions below.
	runCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	done := make(chan error, 1)
	go func() { done <- w.Run(runCtx) }()
	deadline := time.After(25 * time.Second)
	for {
		var status string
		if err = s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
			t.Fatal(err)
		}
		if status == "sent" {
			break
		}
		select {
		case e := <-done:
			t.Fatalf("worker stopped before ACK: %v", e)
		case <-deadline:
			t.Fatalf("ACK timeout: %s", status)
		case <-time.After(10 * time.Millisecond):
		}
	}
	cancel()
	if e := <-done; e != nil && !errors.Is(e, context.Canceled) && !strings.Contains(e.Error(), "context canceled") {
		t.Fatalf("worker stop: %v", e)
	}
	svc.rpc2983.mu.Lock()
	hash, calls := svc.hash, svc.calls
	svc.rpc2983.mu.Unlock()
	if calls != 1 || hash == (common.Hash{}) {
		t.Fatalf("broadcast calls=%d hash=%s", calls, hash)
	}
	ack, err := s.InspectDurableAck2749(ctx, id, hash)
	if err != nil || !ack {
		t.Fatalf("ACK=%v err=%v", ack, err)
	}
	svc.watcherRPC2999.mu.Lock()
	svc.receipt = &types.Receipt{Type: types.LegacyTxType, Status: types.ReceiptStatusSuccessful, TxHash: hash, BlockHash: header.Hash(), BlockNumber: big.NewInt(100), GasUsed: 21000, CumulativeGasUsed: 21000, Logs: []*types.Log{}}
	svc.watcherRPC2999.mu.Unlock()
	cfg := chain.DefaultWatcherConfig()
	cfg.PollInterval = 10 * time.Millisecond
	cfg.StuckTimeout = time.Hour
	poll := func(store *Store) error {
		c, stop := context.WithTimeout(ctx, 90*time.Millisecond)
		defer stop()
		return chain.NewWatcher(store, client, cfg, nil).Run(c)
	}
	if e := poll(s); e != nil && !errors.Is(e, context.DeadlineExceeded) {
		t.Fatal(e)
	}
	check := func(store *Store, want domain.ClaimStatus) {
		t.Helper()
		claim, e := store.GetClaim(ctx, id)
		if e != nil || claim.Status != want {
			t.Fatalf("status=%s want=%s err=%v", claim.Status, want, e)
		}
	}
	check(s, domain.ClaimStatusSent)
	svc.watcherRPC2999.mu.Lock()
	svc.reorg = false
	svc.outage = true
	svc.watcherRPC2999.mu.Unlock()
	if e := poll(s); e == nil {
		t.Fatal("RPC outage silently accepted")
	}
	check(s, domain.ClaimStatusSent)
	// Reopen the database before a fresh watcher reconciles the same signed tx.
	reopened, e := Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer reopened.Close()
	// Iter3003: verify the journal's actual signed transaction, not merely
	// the denormalized hash column or the durable ACK flag.
	var witness []byte
	var recordedHash string
	if e = reopened.db.QueryRowContext(ctx, `SELECT signed_tx,tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&witness, &recordedHash); e != nil {
		t.Fatal(e)
	}
	var signed types.Transaction
	if e = signed.UnmarshalBinary(witness); e != nil || signed.Hash() != hash || recordedHash != hash.Hex() {
		t.Fatalf("signed journal changed across restart: %v", e)
	}
	ack, e = reopened.InspectDurableAck2749(ctx, id, hash)
	if e != nil || !ack {
		t.Fatalf("reopened ACK=%v err=%v", ack, e)
	}
	// Iter3209: restart the payout worker against the same durable journal.
	// The already-ACKed claim must not be broadcast a second time while the
	// watcher has yet to establish finality after a transient RPC outage.
	restartedSender := chain.NewEthSender(client, signer, 31337, chain.GasPolicy{})
	restartedSender.SetJournal(reopened)
	restartedSender.RequireDurableLiveSafety()
	restartedWorker := worker.New(reopened, restartedSender, wc, nil)
	restartCtx, stopRestart := context.WithTimeout(ctx, 70*time.Millisecond)
	restartErr := restartedWorker.Run(restartCtx)
	stopRestart()
	if restartErr != nil && !errors.Is(restartErr, context.DeadlineExceeded) && !errors.Is(restartErr, context.Canceled) {
		t.Fatalf("restarted payout worker: %v", restartErr)
	}
	svc.rpc2983.mu.Lock()
	restartCalls := svc.calls
	svc.rpc2983.mu.Unlock()
	if restartCalls != 1 {
		t.Fatalf("restarted worker repeated a durable payout: %d broadcasts", restartCalls)
	}
	check(reopened, domain.ClaimStatusSent)
	svc.watcherRPC2999.mu.Lock()
	svc.outage = false
	svc.watcherRPC2999.mu.Unlock()
	// Corte6488.23: one 90ms poll can expire before the next receipt/SQL
	// transaction completes on a contended CI runner. Wait for the durable
	// confirmed state with bounded fresh watcher cycles; never weaken the
	// receipt/hash/journal or exact-once assertions below.
	confirmed := false
	for attempt := 0; attempt < 8; attempt++ {
		if e = poll(reopened); e != nil && !errors.Is(e, context.DeadlineExceeded) {
			t.Fatal(e)
		}
		claim, getErr := reopened.GetClaim(ctx, id)
		if getErr != nil {
			t.Fatal(getErr)
		}
		if claim.Status == domain.ClaimStatusConfirmed {
			confirmed = true
			break
		}
		if claim.Status != domain.ClaimStatusSent {
			t.Fatalf("unexpected intermediate claim status=%s", claim.Status)
		}
	}
	if !confirmed {
		t.Fatal("watcher did not persist canonical confirmation after 8 bounded polls")
	}
	check(reopened, domain.ClaimStatusConfirmed)
	// Iter3004: a subsequent independent watcher cycle must be idempotent.
	if e = poll(reopened); e != nil && !errors.Is(e, context.DeadlineExceeded) {
		t.Fatal(e)
	}
	check(reopened, domain.ClaimStatusConfirmed)
	svc.rpc2983.mu.Lock()
	calls = svc.calls
	svc.rpc2983.mu.Unlock()
	if calls != 1 {
		t.Fatalf("duplicate transmission: %d", calls)
	}
}
