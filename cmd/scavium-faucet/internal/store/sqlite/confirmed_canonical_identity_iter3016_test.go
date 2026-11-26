package sqlite

import (
	"context"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type contradictoryRPC3017 struct{ receipt *types.Receipt }

func (r contradictoryRPC3017) TransactionReceipt(context.Context, common.Hash) (*types.Receipt, error) {
	return r.receipt, ethereum.NotFound
}
func (r contradictoryRPC3017) HeaderByNumber(context.Context, *big.Int) (*types.Header, error) {
	panic("must not query header")
}

func TestCanonical3016And3017ContradictoryProviderEvidence(t *testing.T) {
	for _, scenario := range []string{"wrong_transaction_identity", "receipt_and_not_found"} {
		t.Run(scenario, func(t *testing.T) {
			s, id := setupConfirmedProof317(t)
			defer s.Close()
			var txHash, blockHash string
			var height int64
			if err := s.db.QueryRow(`SELECT tx_hash,block_hash,block_number FROM reconciliation_confirmations WHERE claim_id=?`, id).Scan(&txHash, &blockHash, &height); err != nil {
				t.Fatal(err)
			}
			receipt := &types.Receipt{TxHash: common.HexToHash(txHash), BlockHash: common.HexToHash(blockHash), BlockNumber: big.NewInt(height), Status: types.ReceiptStatusSuccessful}
			var rpc confirmationCanonicalReader2937
			if scenario == "wrong_transaction_identity" {
				receipt.TxHash = common.HexToHash("0x1234")
				rpc = malformedReceiptRPC3005{receipt: receipt}
			} else {
				rpc = contradictoryRPC3017{receipt: receipt}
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
			if err := s.db.QueryRow(`SELECT COUNT(*) FROM canonical_audit_cursor_2942 WHERE claim_id<>''`).Scan(&cursorCount); err != nil || cursorCount != 0 {
				t.Fatalf("cursor=%d err=%v", cursorCount, err)
			}
		})
	}
}

// Iter3018: preserve the valid NotFound contract while rejecting the
// contradictory receipt+NotFound response introduced in the previous case.
func TestCanonical3018GenuineNotFoundStillMissingReceipt(t *testing.T) {
	s, _ := setupConfirmedProof317(t)
	defer s.Close()
	rpc := contradictoryRPC3017{receipt: nil}
	page, err := s.AuditConfirmedCanonical2937(context.Background(), rpc, 10)
	if err != nil || len(page) != 1 || page[0].Status != "missing_receipt" {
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
