package main

import (
	"context"
	"database/sql"
	"errors"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

// The embedded ChainClient deliberately has no SendTransaction implementation:
// any broadcast during this recovery acceptance panics instead of hiding a
// duplicate payout. All observational methods use a deterministic fake EVM.
type detachedRecoveryClient6458 struct {
	chain.ChainClient
	recoveryRPC6417
}

func (r *detachedRecoveryClient6458) ChainID(ctx context.Context) (*big.Int, error) {
	return r.recoveryRPC6417.ChainID(ctx)
}
func (r *detachedRecoveryClient6458) BlockNumber(ctx context.Context) (uint64, error) {
	return r.recoveryRPC6417.BlockNumber(ctx)
}
func (r *detachedRecoveryClient6458) HeaderByNumber(ctx context.Context, n *big.Int) (*types.Header, error) {
	return r.recoveryRPC6417.HeaderByNumber(ctx, n)
}
func (r *detachedRecoveryClient6458) TransactionReceipt(ctx context.Context, h common.Hash) (*types.Receipt, error) {
	return r.recoveryRPC6417.TransactionReceipt(ctx, h)
}

// 6458: inspect the SAME durable detached journal before and after authorized,
// fenced canonical reconciliation, including a real SQLite reopen. A read-only
// report never authorizes payment; only the separately fenced Store reconciler
// can commit a successful sufficiently confirmed receipt.
func TestDetached6458InspectionToFencedRecoveryAndRestart(t *testing.T) {
	ctx := context.Background()
	path, header, receipt := detachedFixture6445(t)
	store, err := sqlite.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	genesis := &types.Header{Number: big.NewInt(0), Extra: []byte("6458-genesis")}
	rpc := &detachedRecoveryClient6458{recoveryRPC6417: recoveryRPC6417{
		chainID: 31337, head: 25, header: header, receipt: receipt, genesis: genesis,
	}}
	// The operator's two independent readers may agree, but this is STILL
	// only a diagnostic with no durable state transition.
	before, err := inspect6410(ctx, path, 31337)
	if !errors.Is(err, ErrManualReview6410) || !before.JournalVerified || before.MarkerPresent {
		t.Fatalf("before %+v: %v", before, err)
	}
	second := &detachedRecoveryClient6458{recoveryRPC6417: rpc.recoveryRPC6417}
	evidence, err := corroborateDetachedJournalRPC6445(ctx, path, before, rpc, second, 3)
	if !errors.Is(err, ErrManualReview6410) || evidence.RPC == nil || !evidence.RPC.Corroborated {
		t.Fatalf("corroboration %+v: %v", evidence, err)
	}
	decision := classifyOperatorDecision6429(evidence)
	if decision.Code != "detached_signed_receipt_manual_reconciliation" || decision.PayoutAuthorized || decision.FenceReleaseAuthorized {
		t.Fatalf("unsafe operator decision %+v", decision)
	}
	unchanged := func(stage string, wantStatus string, wantPending, wantProofs int) {
		t.Helper()
		db, e := sql.Open("sqlite", path)
		if e != nil {
			t.Fatal(e)
		}
		defer db.Close()
		var status string
		if e = db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id='claim-6417'`).Scan(&status); e != nil {
			t.Fatal(e)
		}
		var pending, proofs, txs int
		for _, item := range []struct {
			query string
			dest  *int
		}{
			{`SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id='claim-6417' AND resolved_at IS NULL`, &pending},
			{`SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id='claim-6417'`, &proofs},
			{`SELECT COUNT(*) FROM transactions WHERE request_id='claim-6417'`, &txs},
		} {
			if e = db.QueryRowContext(ctx, item.query).Scan(item.dest); e != nil {
				t.Fatal(e)
			}
		}
		if status != wantStatus || pending != wantPending || proofs != wantProofs || txs != wantProofs {
			t.Fatalf("%s: status=%q pending=%d proofs=%d transactions=%d", stage, status, pending, proofs, txs)
		}
	}
	unchanged("read-only dual report", "sending", 1, 0)
	// Both an immature canonical receipt and a fork must preserve the signed
	// reservation, not authorize a competing transfer or silently drop a nonce.
	rpc.head = 11
	premature, e := store.ReconcileConfirmedSignedTransactionsOnce345(ctx, rpc, 3, "operator-6458-immature", 10*time.Second, 1)
	if premature.Resolved != 0 {
		t.Fatalf("immature %+v: %v", premature, e)
	}
	unchanged("immature", "sending", 1, 0)
	rpc.head = 25
	rpc.header = &types.Header{Number: big.NewInt(10), Extra: []byte("6458-fork")}
	fork, e := store.ReconcileConfirmedSignedTransactionsOnce345(ctx, rpc, 3, "operator-6458-fork", 10*time.Second, 1)
	if fork.Resolved != 0 {
		t.Fatalf("fork %+v: %v", fork, e)
	}
	unchanged("noncanonical", "sending", 1, 0)
	// Only the canonical successful receipt permits the independent fenced
	// reconciliation transaction. The inspector remains read-only throughout.
	rpc.header = header
	resolved, e := store.ReconcileConfirmedSignedTransactionsOnce345(ctx, rpc, 3, "operator-6458-authorized", 10*time.Second, 1)
	if e != nil || resolved.Resolved != 1 || resolved.Unresolved != 0 {
		t.Fatalf("canonical %+v: %v", resolved, e)
	}
	unchanged("canonical ACK", "confirmed", 0, 1)
	clean, e := inspect6410(ctx, path, 31337)
	if e != nil || clean.Status != "no_broadcast_marker" || clean.UnresolvedSigned != 0 || clean.SendingReservations != 0 {
		t.Fatalf("after ACK %+v: %v", clean, e)
	}
	if e := store.Close(); e != nil {
		t.Fatal(e)
	}
	reopened, e := sqlite.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer reopened.Close()
	repeated, e := reopened.ReconcileConfirmedSignedTransactionsOnce345(ctx, rpc, 3, "operator-6458-repeat", 10*time.Second, 1)
	if e != nil || repeated.Resolved != 0 {
		t.Fatalf("restart duplicated payment: %+v %v", repeated, e)
	}
	unchanged("restart", "confirmed", 0, 1)
	if receipt.TxHash == (common.Hash{}) {
		t.Fatal("fixture did not create signed transaction")
	}
}
