package sqlite

import (
	"context"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// A provider can return an inconsistent header even when a receipt repeats
// the previously persisted block hash. Never resolve an alert on that basis.
func TestCanonicalAudit2962RejectsHeaderHeightMismatch(t *testing.T) {
	s, id := setupConfirmedProof317(t)
	defer s.Close()
	var txHash, blockHash string
	var height int64
	if err := s.db.QueryRow(`SELECT tx_hash,block_hash,block_number FROM reconciliation_confirmations WHERE claim_id=?`, id).Scan(&txHash, &blockHash, &height); err != nil {
		t.Fatal(err)
	}
	receipt := &types.Receipt{TxHash: common.HexToHash(txHash), BlockHash: common.HexToHash(blockHash), BlockNumber: big.NewInt(height), Status: types.ReceiptStatusSuccessful}
	// This header is deliberately inconsistent with the requested height.
	header := &types.Header{Number: big.NewInt(height + 1)}
	got, err := s.AuditConfirmedCanonical2937(context.Background(), auditRPC2937{receipt: receipt, header: header}, 10)
	if err != nil || len(got) != 1 || got[0].Status != "orphaned_receipt" {
		t.Fatalf("inconsistent header accepted: %+v %v", got, err)
	}
}
