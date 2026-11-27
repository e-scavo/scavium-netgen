package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// 3387: invalid identity is rejected even with a usable RPC adapter and a
// durable SQLite fence. No diagnostic observation may be persisted.
func TestRecovery3387InvisibleIdentityDoesNotPersistObservation(t *testing.T) {
	ctx := context.Background()
	s, id := setupSendingRPC235(t)
	token, err := s.AcquireReconciliationFence(ctx, "owner-3387", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	rpc := &reconciliationRPC86{chainID: 31337, height: 105, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	for _, bad := range []string{id + "\u200b", id + "\u202e", id + "\ninside"} {
		if _, err := s.InspectAndRecordSendingObservation(ctx, rpc, bad, 3, *token); err == nil {
			t.Fatalf("accepted %q", bad)
		}
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_observations`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("persisted %d observations", count)
	}
	assertPendingWithoutProof320(t, s, id)
}
