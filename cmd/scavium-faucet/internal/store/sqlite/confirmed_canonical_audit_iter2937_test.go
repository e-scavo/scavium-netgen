package sqlite

import (
	"context"
	"errors"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"math/big"
	"testing"
)

type auditRPC2937 struct {
	receipt *types.Receipt
	header  *types.Header
	err     error
}

func (r auditRPC2937) TransactionReceipt(context.Context, common.Hash) (*types.Receipt, error) {
	return r.receipt, r.err
}
func (r auditRPC2937) HeaderByNumber(context.Context, *big.Int) (*types.Header, error) {
	return r.header, nil
}

func TestCanonicalAudit2937ReadOnlyClassifications(t *testing.T) {
	s, id := setupConfirmedProof317(t)
	defer s.Close()
	ctx := context.Background()
	var hash, block string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash,block_hash FROM reconciliation_confirmations WHERE claim_id=?`, id).Scan(&hash, &block); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	receipt := &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: common.HexToHash(block), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful}
	cases := []struct {
		name string
		rpc  auditRPC2937
		want string
	}{
		{"missing", auditRPC2937{err: ethereum.NotFound}, "missing_receipt"},
		{"unavailable", auditRPC2937{err: errors.New("temporary RPC outage")}, "rpc_unavailable"},
		{"changed", auditRPC2937{receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: common.HexToHash("0xdead"), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful}}, "changed_receipt"},
		{"orphaned", auditRPC2937{receipt: receipt, header: header}, "orphaned_receipt"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := s.AuditConfirmedCanonical2937(ctx, tc.rpc, 10)
			if err != nil || len(result) != 1 || result[0].Status != tc.want {
				t.Fatalf("result=%+v err=%v", result, err)
			}
			var count int
			if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM reconciliation_confirmations WHERE claim_id=?`, id).Scan(&count); err != nil || count != 1 {
				t.Fatalf("proof changed %d %v", count, err)
			}
		})
	}
	if _, err := s.AuditConfirmedCanonical2937(ctx, auditRPC2937{}, 0); err == nil {
		t.Fatal("invalid limit accepted")
	}
}
