package sqlite

import (
	"context"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// A provider that omits identity or returns a non-Ethereum status must never
// produce an actionable reorg alert or move the durable audit cursor.
func TestCanonical3007To3009IncompleteIdentityAndStatus(t *testing.T) {
	s, id := setupConfirmedProof317(t)
	defer s.Close()
	var txHash, blockHash string
	var height int64
	if err := s.db.QueryRow(`SELECT tx_hash,block_hash,block_number FROM reconciliation_confirmations WHERE claim_id=?`, id).Scan(&txHash, &blockHash, &height); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name              string
		txHash, blockHash common.Hash
		status            uint64
	}{
		{"missing_transaction_hash", common.Hash{}, common.HexToHash(blockHash), types.ReceiptStatusSuccessful},
		{"missing_block_hash", common.HexToHash(txHash), common.Hash{}, types.ReceiptStatusSuccessful},
		{"unknown_receipt_status", common.HexToHash(txHash), common.HexToHash(blockHash), 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rpc := malformedReceiptRPC3005{receipt: &types.Receipt{TxHash: tc.txHash, BlockHash: tc.blockHash, BlockNumber: big.NewInt(height), Status: tc.status}}
			page, err := s.AuditConfirmedCanonical2937(context.Background(), rpc, 10)
			if err != nil || len(page) != 1 || page[0].Status != "rpc_unavailable" {
				t.Fatalf("page=%+v err=%v", page, err)
			}
			n, err := s.RunCanonicalAuditCycle2942(context.Background(), rpc, 10)
			if err == nil || n != 0 {
				t.Fatalf("cycle n=%d err=%v", n, err)
			}
			var count int
			if err := s.db.QueryRow(`SELECT COUNT(*) FROM canonical_confirmation_alerts_2940`).Scan(&count); err != nil { // table may not exist on an empty installation
				if err := s.db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='canonical_confirmation_alerts_2940'`).Scan(&count); err != nil {
					t.Fatal(err)
				}
				if count != 0 {
					t.Fatalf("unexpected alerts table")
				}
			} else if count != 0 {
				t.Fatalf("alerts=%d", count)
			}
		})
	}
}
