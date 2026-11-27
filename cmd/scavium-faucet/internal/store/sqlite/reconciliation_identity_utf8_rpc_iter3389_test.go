package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Iter3389: reject malformed UTF-8 even when the RPC client is usable and
// the reconciliation lease is live. No diagnostic observation is durable.
func TestRecovery3389MalformedUTF8WithRPCDoesNotPersist(t *testing.T) {
	ctx := context.Background()
	s, id := setupSendingRPC235(t)
	token, err := s.AcquireReconciliationFence(ctx, "owner-3389", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	rpc := &reconciliationRPC86{chainID: 31337, height: 105, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	for _, bad := range []string{id + string([]byte{0xff}), id + "\ufffd", string([]byte{0xc3, 0x28}) + id} {
		if _, err := s.InspectAndRecordSendingObservation(ctx, rpc, bad, 3, *token); err == nil {
			t.Fatalf("accepted %q", bad)
		}
	}
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_observations`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("persisted %d observations", n)
	}
	assertPendingWithoutProof320(t, s, id)
}
