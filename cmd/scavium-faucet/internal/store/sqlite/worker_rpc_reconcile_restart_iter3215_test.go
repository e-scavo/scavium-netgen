package sqlite

import (
	"context"
	"errors"
	"math/big"
	"path/filepath"
	"testing"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/rpc"
	"net/http/httptest"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter3215: a real HTTP RPC timeout after durable signed preparation must
// survive a SQLite process restart. Canonical on-chain reconciliation, not a
// retry of Send, is the only operation allowed to resolve the original claim.
func TestWorker3215AmbiguousHTTPRPCReconcileAfterRestart(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "recovery.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	signer := signer2983{}
	const id = "ambiguous-recovery-3215"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,token_id,token_decimals,amount_wei,status,created_at,updated_at) VALUES(?,?,'',0,'1000000000000000000','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, signer.Address().Hex()); err != nil {
		t.Fatal(err)
	}
	service := &rpc2983{store: s, claim: id, fail: true}
	rpcServer := rpc.NewServer()
	if err = rpcServer.RegisterName("eth", service); err != nil {
		t.Fatal(err)
	}
	httpServer := httptest.NewServer(rpcServer)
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
	if _, err = sender.Send(ctx, claim); err == nil {
		t.Fatal("ambiguous RPC unexpectedly accepted")
	}
	service.mu.Lock()
	hash, calls := service.hash, service.calls
	service.mu.Unlock()
	if calls != 1 || hash == (common.Hash{}) {
		t.Fatalf("initial broadcast calls=%d hash=%s", calls, hash)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	ack, err := reopened.InspectDurableAck2749(ctx, id, hash)
	if err != nil || ack {
		t.Fatalf("premature ACK %v %v", ack, err)
	}
	canonical := &types.Header{Number: big.NewInt(100), Extra: []byte("iter3215-canonical")}
	chainRPC := &reconciliationRPC86{chainID: 31337, height: 105, receiptErr: ethereum.NotFound}
	first, err := reopened.ReconcileConfirmedSignedTransactions(ctx, chainRPC, 3)
	if err != nil || first.Resolved != 0 || first.Unresolved != 1 {
		t.Fatalf("unmined summary %+v %v", first, err)
	}
	chainRPC.receiptErr = nil
	chainRPC.header = canonical
	chainRPC.receipt = &types.Receipt{TxHash: hash, BlockHash: canonical.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}
	// Iter3216: a receipt with insufficient confirmations is not a resolution;
	// nor is a receipt whose block hash differs from the canonical header.
	chainRPC.height = 101
	immature, err := reopened.ReconcileConfirmedSignedTransactions(ctx, chainRPC, 3)
	if err != nil || immature.Resolved != 0 || immature.Unresolved != 1 {
		t.Fatalf("immature receipt %+v %v", immature, err)
	}
	chainRPC.height = 105
	chainRPC.receipt.BlockHash = common.HexToHash("0xdeadbeef")
	_, err = reopened.ReconcileConfirmedSignedTransactions(ctx, chainRPC, 3)
	if err == nil {
		t.Fatal("noncanonical receipt resolved ambiguous payment")
	}
	chainRPC.receipt.BlockHash = canonical.Hash()

	second, err := reopened.ReconcileConfirmedSignedTransactions(ctx, chainRPC, 3)
	if err != nil || second.Resolved != 1 || second.Unresolved != 0 {
		t.Fatalf("confirmed summary %+v %v", second, err)
	}
	third, err := reopened.ReconcileConfirmedSignedTransactions(ctx, chainRPC, 3)
	if err != nil || third.Inspected != 0 {
		t.Fatalf("idempotent summary %+v %v", third, err)
	}
	var status string
	if err = reopened.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil || status != "confirmed" {
		t.Fatalf("status=%q %v", status, err)
	}
	service.mu.Lock()
	after := service.calls
	service.mu.Unlock()
	if after != 1 || chainRPC.sends != 0 {
		t.Fatalf("recovery rebroadcast: HTTP=%d chain=%d", after, chainRPC.sends)
	}
	if _, err = sender.Send(ctx, claim); err == nil || !chain.IsSenderBlocked(err) {
		t.Fatalf("old sender must remain blocked: %v", err)
	}
	if !errors.Is(ctx.Err(), nil) {
		t.Fatal("unexpected context cancellation")
	}
}
