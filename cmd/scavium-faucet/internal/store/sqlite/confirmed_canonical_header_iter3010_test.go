package sqlite

import (
	"context"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type inconsistentHeaderRPC3010 struct {
	receipt *types.Receipt
	header  *types.Header
}

func (r inconsistentHeaderRPC3010) TransactionReceipt(context.Context, common.Hash) (*types.Receipt, error) {
	return r.receipt, nil
}
func (r inconsistentHeaderRPC3010) HeaderByNumber(context.Context, *big.Int) (*types.Header, error) {
	return r.header, nil
}

func TestCanonical3010And3011MalformedHeaderDoesNotAdvanceCursor(t *testing.T) {
	for _, tc := range []struct {
		name   string
		number *big.Int
	}{
		{"missing_header_height", nil}, {"wrong_header_height", big.NewInt(999999)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, id := setupConfirmedProof317(t)
			defer s.Close()
			var txHash, blockHash string
			var height int64
			if err := s.db.QueryRow(`SELECT tx_hash,block_hash,block_number FROM reconciliation_confirmations WHERE claim_id=?`, id).Scan(&txHash, &blockHash, &height); err != nil {
				t.Fatal(err)
			}
			rpc := inconsistentHeaderRPC3010{
				receipt: &types.Receipt{TxHash: common.HexToHash(txHash), BlockHash: common.HexToHash(blockHash), BlockNumber: big.NewInt(height), Status: types.ReceiptStatusSuccessful},
				header:  &types.Header{Number: tc.number, GasLimit: 30000000, Difficulty: big.NewInt(0)},
			}
			page, err := s.AuditConfirmedCanonical2937(context.Background(), rpc, 10)
			if err != nil || len(page) != 1 || page[0].Status != "rpc_unavailable" {
				t.Fatalf("page=%+v err=%v", page, err)
			}
			n, err := s.RunCanonicalAuditCycle2942(context.Background(), rpc, 10)
			if err == nil || n != 0 {
				t.Fatalf("cycle n=%d err=%v", n, err)
			}
			var cursorCount int
			if err := s.db.QueryRow(`SELECT COUNT(*) FROM canonical_audit_cursor_2942 WHERE claim_id<>''`).Scan(&cursorCount); err != nil {
				t.Fatal(err)
			}
			if cursorCount != 0 {
				t.Fatalf("cursor unexpectedly advanced: %d", cursorCount)
			}
		})
	}
}

// Iter3012: distinguish a coherent competing block at the requested height
// (actionable reorg evidence) from malformed header metadata (RPC uncertainty).
func TestCanonical3012CompetingHeaderStillTriggersAlert(t *testing.T) {
	s, id := setupConfirmedProof317(t)
	defer s.Close()
	var txHash, blockHash string
	var height int64
	if err := s.db.QueryRow(`SELECT tx_hash,block_hash,block_number FROM reconciliation_confirmations WHERE claim_id=?`, id).Scan(&txHash, &blockHash, &height); err != nil {
		t.Fatal(err)
	}
	rpc := inconsistentHeaderRPC3010{
		receipt: &types.Receipt{TxHash: common.HexToHash(txHash), BlockHash: common.HexToHash(blockHash), BlockNumber: big.NewInt(height), Status: types.ReceiptStatusSuccessful},
		header:  &types.Header{Number: big.NewInt(height), GasLimit: 30000000, Difficulty: big.NewInt(1)},
	}
	if rpc.header.Hash() == rpc.receipt.BlockHash {
		t.Fatal("test must use a competing header")
	}
	page, err := s.AuditConfirmedCanonical2937(context.Background(), rpc, 10)
	if err != nil || len(page) != 1 || page[0].Status != "orphaned_receipt" {
		t.Fatalf("page=%+v err=%v", page, err)
	}
	n, err := s.RunCanonicalAuditCycle2942(context.Background(), rpc, 10)
	if err != nil || n != 1 {
		t.Fatalf("cycle n=%d err=%v", n, err)
	}
	summary, err := s.CanonicalAlertSummary2956(context.Background())
	if err != nil || summary.Active != 1 {
		t.Fatalf("summary=%+v err=%v", summary, err)
	}
}
