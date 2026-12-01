package sqlite

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/rpc"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
)

// recoveryWire5262 speaks real Ethereum JSON-RPC over HTTP. These tests run
// the durable SQLite recovery path through the production chain.Client.
type recoveryWire5262 struct {
	receipt      *types.Receipt
	header       *types.Header
	height       string
	chainID      string
	outage       bool
	missing      bool
	reorg        bool
	receiptReads int
	outageAt     int
	headers      int
	flipHeaderAt int
}

func (s *recoveryWire5262) ChainId(context.Context) (string, error) {
	if s.chainID != "" {
		return s.chainID, nil
	}
	return "0x7a69", nil
}
func (s *recoveryWire5262) BlockNumber(context.Context) (string, error) { return s.height, nil }
func (s *recoveryWire5262) GetTransactionReceipt(context.Context, common.Hash) (*types.Receipt, error) {
	s.receiptReads++
	if s.outage || (s.outageAt > 0 && s.receiptReads >= s.outageAt) {
		return nil, errors.New("simulated RPC interruption")
	}
	if s.missing {
		return nil, nil
	}
	return s.receipt, nil
}
func (s *recoveryWire5262) GetBlockByNumber(context.Context, string, bool) (*types.Header, error) {
	s.headers++
	if s.reorg || (s.flipHeaderAt > 0 && s.headers >= s.flipHeaderAt) {
		return &types.Header{Number: big.NewInt(100), Difficulty: big.NewInt(1), GasLimit: 30000000}, nil
	}
	return s.header, nil
}
func setupRecoveryWire5262(t *testing.T) (*Store, string, *chain.Client, *recoveryWire5262) {
	t.Helper()
	store, id := setupSendingRPC235(t)
	t.Cleanup(func() { store.Close() })
	var txHash string
	if err := store.db.QueryRow(`SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&txHash); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100), Difficulty: big.NewInt(0), GasLimit: 30000000}
	wire := &recoveryWire5262{header: header, height: "0x65", receipt: &types.Receipt{Type: types.LegacyTxType, Status: types.ReceiptStatusSuccessful, TxHash: common.HexToHash(txHash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), GasUsed: 21000, CumulativeGasUsed: 21000, Logs: []*types.Log{}}}
	server := rpc.NewServer()
	if err := server.RegisterName("eth", wire); err != nil {
		t.Fatal(err)
	}
	httpServer := httptest.NewServer(server)
	t.Cleanup(httpServer.Close)
	client, err := chain.NewClient(context.Background(), httpServer.URL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(client.Close)
	return store, id, client, wire
}
func TestRecovery5262HTTPFencedFinality(t *testing.T) {
	s, id, client, wire := setupRecoveryWire5262(t)
	ctx := context.Background()
	lease, err := s.AcquireReconciliationFence(ctx, "wire-5262", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	wire.height = "0x64" // only one confirmation, not enough to commit
	pending, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, client, 2, *lease, 1)
	if err != nil || pending.Resolved != 0 {
		t.Fatalf("immature %+v: %v", pending, err)
	}
	var status string
	if err := s.db.QueryRow(`SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("premature status %s: %v", status, err)
	}
	wire.height = "0x65"
	final, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, client, 2, *lease, 1)
	if err != nil || final.Resolved != 1 {
		t.Fatalf("canonical final %+v: %v", final, err)
	}
	var pendingAttempts int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, id).Scan(&pendingAttempts); err != nil || pendingAttempts != 0 {
		t.Fatalf("unresolved %d: %v", pendingAttempts, err)
	}
}
func TestRecovery5263HTTPReorgOutageAndRestart(t *testing.T) {
	for _, scenario := range []string{"reorg", "outage", "missing"} {
		t.Run(scenario, func(t *testing.T) {
			s, id, client, wire := setupRecoveryWire5262(t)
			ctx := context.Background()
			lease, err := s.AcquireReconciliationFence(ctx, "wire-5263", time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			switch scenario {
			case "reorg":
				wire.reorg = true
			case "outage":
				wire.outage = true
			case "missing":
				wire.missing = true
			}
			result, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, client, 2, *lease, 1)
			if result.Resolved != 0 {
				t.Fatalf("unsafe resolution %+v %v", result, err)
			}
			if scenario != "missing" && err == nil {
				t.Fatalf("expected RPC inconsistency %s: %+v", scenario, result)
			}
			var status string
			if e := s.db.QueryRow(`SELECT status FROM requests WHERE id=?`, id).Scan(&status); e != nil || status != "sending" {
				t.Fatalf("state after %s: %s %v", scenario, status, e)
			}
			var pending int
			if e := s.db.QueryRow(`SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, id).Scan(&pending); e != nil || pending != 1 {
				t.Fatalf("journal after %s: %d %v", scenario, pending, e)
			}
			wire.reorg = false
			wire.outage = false
			wire.missing = false
			result, err = s.ReconcileConfirmedSignedTransactionsFenced(ctx, client, 2, *lease, 1)
			if err != nil || result.Resolved != 1 {
				t.Fatalf("recovery from %s %+v %v", scenario, result, err)
			}
		})
	}
}

// A canonical header that changes only after the initial RPC observations
// must not allow the fenced SQLite writer to publish a final claim.
func TestRecovery5264HTTPLateReorgBeforeCommit(t *testing.T) {
	for _, flip := range []int{2, 3, 4, 5} {
		t.Run(fmt.Sprint(flip), func(t *testing.T) {
			s, id, client, wire := setupRecoveryWire5262(t)
			ctx := context.Background()
			lease, err := s.AcquireReconciliationFence(ctx, "wire-5264", time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			wire.flipHeaderAt = flip
			result, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, client, 2, *lease, 1)
			if err == nil || result.Resolved != 0 {
				t.Fatalf("late reorg at header %d finalized: %+v %v (header reads=%d)", flip, result, err, wire.headers)
			}
			var status string
			if e := s.db.QueryRow(`SELECT status FROM requests WHERE id=?`, id).Scan(&status); e != nil || status != "sending" {
				t.Fatalf("status %s %v", status, e)
			}
			var unresolved int
			if e := s.db.QueryRow(`SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, id).Scan(&unresolved); e != nil || unresolved != 1 {
				t.Fatalf("journal %d %v", unresolved, e)
			}
			wire.flipHeaderAt = 0
			wire.headers = 0
			result, err = s.ReconcileConfirmedSignedTransactionsFenced(ctx, client, 2, *lease, 1)
			if err != nil || result.Resolved != 1 {
				t.Fatalf("recovered %+v %v", result, err)
			}
		})
	}
}

// A wire provider may switch to a different chain between runs. Reopening
// SQLite must preserve the unresolved journal without authorizing rebroadcast.
func TestRecovery5265HTTPChainSwitchAcrossSQLiteReopen(t *testing.T) {
	s, id, client, wire := setupRecoveryWire5262(t)
	ctx := context.Background()
	var seq int
	var dbName, path string
	if err := s.db.QueryRowContext(ctx, "PRAGMA database_list").Scan(&seq, &dbName, &path); err != nil {
		t.Fatal(err)
	}
	lease, err := s.AcquireReconciliationFence(ctx, "wire-5265-original", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	wire.chainID = "0x1"
	result, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, client, 2, *lease, 1)
	if err == nil || result.Resolved != 0 {
		t.Fatalf("chain switch %+v %v", result, err)
	}
	other, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	if err := s.ReleaseReconciliationFence(ctx, *lease); err != nil {
		t.Fatal(err)
	}
	next, err := other.AcquireReconciliationFence(ctx, "wire-5265-successor", time.Minute)
	if err != nil || next.Generation <= lease.Generation {
		t.Fatalf("successor %+v %v", next, err)
	}
	var pending int
	if err := other.db.QueryRow(`SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, id).Scan(&pending); err != nil || pending != 1 {
		t.Fatalf("journal %d %v", pending, err)
	}
	wire.chainID = "0x7a69"
	result, err = other.ReconcileConfirmedSignedTransactionsFenced(ctx, client, 2, *next, 1)
	if err != nil || result.Resolved != 1 {
		t.Fatalf("reopened recovery %+v %v", result, err)
	}
}

// A wire failure arriving after the first successful receipt observation is
// still an incomplete recovery, never a partial durable success.
func TestRecovery5266HTTPLateReceiptOutage(t *testing.T) {
	for _, at := range []int{2, 3, 4} {
		t.Run(fmt.Sprint(at), func(t *testing.T) {
			s, id, client, wire := setupRecoveryWire5262(t)
			ctx := context.Background()
			lease, err := s.AcquireReconciliationFence(ctx, "wire-5266", time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			wire.outageAt = at
			result, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, client, 2, *lease, 1)
			if err == nil || result.Resolved != 0 {
				t.Fatalf("receipt outage at %d: %+v %v (reads %d)", at, result, err, wire.receiptReads)
			}
			var status string
			if e := s.db.QueryRow(`SELECT status FROM requests WHERE id=?`, id).Scan(&status); e != nil || status != "sending" {
				t.Fatalf("status %s %v", status, e)
			}
			wire.outageAt = 0
			result, err = s.ReconcileConfirmedSignedTransactionsFenced(ctx, client, 2, *lease, 1)
			if err != nil || result.Resolved != 1 {
				t.Fatalf("recovery from wire failure %+v %v", result, err)
			}
		})
	}
}
