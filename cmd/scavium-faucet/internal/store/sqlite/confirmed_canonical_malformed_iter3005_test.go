package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"math/big"
	"testing"
)

type malformedReceiptRPC3005 struct{ receipt *types.Receipt }

func (r malformedReceiptRPC3005) TransactionReceipt(context.Context, common.Hash) (*types.Receipt, error) {
	return r.receipt, nil
}
func (r malformedReceiptRPC3005) HeaderByNumber(context.Context, *big.Int) (*types.Header, error) {
	panic("header must not be queried for incomplete receipt")
}

func TestCanonical3005IncompleteReceiptIsRPCUncertainty(t *testing.T) {
	s, id := setupConfirmedProof317(t)
	defer s.Close()
	var txHash, blockHash string
	if err := s.db.QueryRow(`SELECT tx_hash,block_hash FROM reconciliation_confirmations WHERE claim_id=?`, id).Scan(&txHash, &blockHash); err != nil {
		t.Fatal(err)
	}
	rpc := malformedReceiptRPC3005{receipt: &types.Receipt{TxHash: common.HexToHash(txHash), BlockHash: common.HexToHash(blockHash), Status: types.ReceiptStatusSuccessful}}
	page, err := s.AuditConfirmedCanonical2937(context.Background(), rpc, 10)
	if err != nil || len(page) != 1 || page[0].Status != "rpc_unavailable" {
		t.Fatalf("page=%+v err=%v", page, err)
	}
	n, err := s.RunCanonicalAuditCycle2942(context.Background(), rpc, 10)
	if err == nil || n != 0 {
		t.Fatalf("cycle n=%d err=%v", n, err)
	}
	var count int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM canonical_audit_cursor_2942 WHERE claim_id<>''`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("cursor advanced: %d", count)
	}
}

// Iter3006: impossible block heights from an incomplete/malicious provider
// are transport uncertainty, never actionable evidence of a chain reorg.
func TestCanonical3006InvalidRPCBlockHeights(t *testing.T) {
	s, id := setupConfirmedProof317(t)
	defer s.Close()
	var txHash, blockHash string
	if err := s.db.QueryRow(`SELECT tx_hash,block_hash FROM reconciliation_confirmations WHERE claim_id=?`, id).Scan(&txHash, &blockHash); err != nil {
		t.Fatal(err)
	}
	for _, height := range []*big.Int{big.NewInt(-1), new(big.Int).Lsh(big.NewInt(1), 70)} {
		rpc := malformedReceiptRPC3005{receipt: &types.Receipt{TxHash: common.HexToHash(txHash), BlockHash: common.HexToHash(blockHash), BlockNumber: height, Status: types.ReceiptStatusSuccessful}}
		page, err := s.AuditConfirmedCanonical2937(context.Background(), rpc, 10)
		if err != nil || len(page) != 1 || page[0].Status != "rpc_unavailable" {
			t.Fatalf("height=%s page=%+v err=%v", height, page, err)
		}
	}
}
