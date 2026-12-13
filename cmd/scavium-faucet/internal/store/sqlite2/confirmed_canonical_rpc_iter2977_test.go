package sqlite

import (
	"context"
	"errors"
	"math/big"
	"net/http/httptest"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/rpc"
)

type canonicalRPCService2977 struct {
	receipt     *types.Receipt
	header      *types.Header
	missing     bool
	unavailable bool
}

func (s *canonicalRPCService2977) GetTransactionReceipt(_ context.Context, _ common.Hash) (*types.Receipt, error) {
	if s.unavailable {
		return nil, errors.New("controlled JSON-RPC outage")
	}
	if s.missing {
		return nil, nil
	}
	return s.receipt, nil
}
func (s *canonicalRPCService2977) GetBlockByNumber(_ context.Context, _ string, _ bool) (*types.Header, error) {
	return s.header, nil
}

// Uses the real go-ethereum HTTP JSON-RPC client, not an in-process interface
// fake. The service is deterministic; this is not certification of a live node.
func TestCanonicalRPC2977HTTPReceiptAndHeader(t *testing.T) {
	s, id := setupConfirmedProof317(t)
	defer s.Close()
	var txHash, blockHash string
	var height int64
	if err := s.db.QueryRow(`SELECT tx_hash,block_hash,block_number FROM reconciliation_confirmations WHERE claim_id=?`, id).Scan(&txHash, &blockHash, &height); err != nil {
		t.Fatal(err)
	}
	server := rpc.NewServer()
	svc := &canonicalRPCService2977{}
	if err := server.RegisterName("eth", svc); err != nil {
		t.Fatal(err)
	}
	httpServer := httptest.NewServer(server)
	defer httpServer.Close()
	client, err := chain.NewClient(context.Background(), httpServer.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	ctx := context.Background()
	svc.missing = true
	page, err := s.AuditConfirmedCanonical2937(ctx, client, 10)
	if err != nil || len(page) != 1 || page[0].Status != "missing_receipt" {
		t.Fatalf("missing page=%+v err=%v", page, err)
	}
	svc.missing = false
	svc.receipt = &types.Receipt{Type: types.LegacyTxType, Status: types.ReceiptStatusSuccessful, TxHash: common.HexToHash(txHash), BlockHash: common.HexToHash(blockHash), BlockNumber: big.NewInt(height), GasUsed: 21000, CumulativeGasUsed: 21000, Logs: []*types.Log{}}
	svc.header = &types.Header{Number: big.NewInt(height), GasLimit: 30000000, Difficulty: big.NewInt(0)}
	_, he := client.HeaderByNumber(ctx, big.NewInt(height))
	t.Logf("header decode: %v", he)
	page, err = s.AuditConfirmedCanonical2937(ctx, client, 10)
	if err != nil || len(page) != 1 || page[0].Status != "changed_receipt" && page[0].Status != "orphaned_receipt" {
		t.Fatalf("inconsistent block page=%+v err=%v", page, err)
	}
}

// Iter2978 exercises the real JSON-RPC wire path through the durable cursor,
// alert lifecycle and recovery. No payment state or broadcast is modified.
func TestCanonicalRPC2978HTTPReorgAndRecoveryCycle(t *testing.T) {
	s, id := setupConfirmedProof317(t)
	defer s.Close()
	ctx := context.Background()
	var txHash string
	var height int64
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash,block_number FROM reconciliation_confirmations WHERE claim_id=?`, id).Scan(&txHash, &height); err != nil {
		t.Fatal(err)
	}
	canonicalHeader := &types.Header{Number: big.NewInt(height), Difficulty: big.NewInt(0), GasLimit: 30000000}
	canonicalHash := canonicalHeader.Hash()
	if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_confirmations SET block_hash=? WHERE claim_id=?`, canonicalHash.Hex(), id); err != nil {
		t.Fatal(err)
	}
	svc := &canonicalRPCService2977{receipt: &types.Receipt{Type: types.LegacyTxType, Status: types.ReceiptStatusSuccessful, TxHash: common.HexToHash(txHash), BlockHash: canonicalHash, BlockNumber: big.NewInt(height), GasUsed: 21000, CumulativeGasUsed: 21000, Logs: []*types.Log{}}, header: canonicalHeader}
	rpcServer := rpc.NewServer()
	if err := rpcServer.RegisterName("eth", svc); err != nil {
		t.Fatal(err)
	}
	httpServer := httptest.NewServer(rpcServer)
	defer httpServer.Close()
	client, err := chain.NewClient(context.Background(), httpServer.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	cycle := func(wantCount int, wantActive, wantResolved int64) {
		t.Helper()
		n, err := s.RunCanonicalAuditCycleLeased2948(ctx, client, 10)
		if err != nil || n != wantCount {
			t.Fatalf("cycle n=%d err=%v", n, err)
		}
		summary, err := s.CanonicalAlertSummary2956(ctx)
		if err != nil || summary.Active != wantActive || summary.Resolved != wantResolved {
			t.Fatalf("summary=%+v err=%v", summary, err)
		}
	}
	cycle(1, 0, 0)                                                                                        // canonical
	cycle(0, 0, 0)                                                                                        // reset cursor at end of pass
	svc.header = &types.Header{Number: big.NewInt(height), Difficulty: big.NewInt(1), GasLimit: 30000000} // same height, different hash
	cycle(1, 1, 0)                                                                                        // orphaned
	cycle(0, 1, 0)
	svc.header = canonicalHeader
	cycle(1, 0, 1) // resolved without reopening payment
	var proofCount int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, id).Scan(&proofCount); err != nil {
		t.Fatal(err)
	}
	if proofCount != 1 {
		t.Fatal("confirmation unexpectedly removed")
	}
}

// Iter2979: an HTTP JSON-RPC outage must not advance the durable cursor or
// create a false reorg alert. Recovery resumes the same proof on the next pass.
func TestCanonicalRPC2979OutageKeepsCursorAndRetries(t *testing.T) {
	s, id := setupConfirmedProof317(t)
	defer s.Close()
	svc := &canonicalRPCService2977{unavailable: true}
	rpcServer := rpc.NewServer()
	if err := rpcServer.RegisterName("eth", svc); err != nil {
		t.Fatal(err)
	}
	httpServer := httptest.NewServer(rpcServer)
	defer httpServer.Close()
	client, err := chain.NewClient(context.Background(), httpServer.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	ctx := context.Background()
	if n, err := s.RunCanonicalAuditCycleLeased2948(ctx, client, 10); n != 0 || err == nil {
		t.Fatalf("outage n=%d err=%v", n, err)
	}
	var cursorRows int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM canonical_audit_cursor_2942 WHERE claim_id<>''`).Scan(&cursorRows); err != nil {
		t.Fatal(err)
	}
	if cursorRows != 0 {
		t.Fatal("outage advanced cursor")
	}
	svc.unavailable = false
	svc.missing = true
	if n, err := s.RunCanonicalAuditCycleLeased2948(ctx, client, 10); n != 1 || err != nil {
		t.Fatalf("retry n=%d err=%v", n, err)
	}
	var cursor string
	if err := s.db.QueryRowContext(ctx, `SELECT claim_id FROM canonical_audit_cursor_2942 WHERE id=1`).Scan(&cursor); err != nil || cursor != id {
		t.Fatalf("cursor=%q err=%v", cursor, err)
	}
	summary, err := s.CanonicalAlertSummary2956(ctx)
	if err != nil || summary.Active != 1 {
		t.Fatalf("missing receipt alert=%+v err=%v", summary, err)
	}
}
