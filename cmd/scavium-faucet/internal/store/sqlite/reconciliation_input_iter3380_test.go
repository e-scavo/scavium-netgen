package sqlite

import (
	"context"
	"math/big"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// 3380: observation and confirmation must agree on exact claim identity.
// A padded claim identifier cannot cause an RPC call or a durable observation.
func TestRecovery3380RejectWhitespaceClaimBeforeRPC(t *testing.T) {
	ctx := context.Background()
	s, id := setupSendingRPC235(t)
	token, err := s.AcquireReconciliationFence(ctx, "owner-3380", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	rpc := &reconciliationRPC86{chainID: 31337, height: 105, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	for _, bad := range []string{" " + id, id + " ", "\t" + id, id + "\n"} {
		_, err = s.InspectAndRecordSendingObservation(ctx, rpc, bad, 3, *token)
		if err == nil || !strings.Contains(err.Error(), "invalid fenced observation input") {
			t.Fatalf("input %q: %v", bad, err)
		}
	}
	assertPendingWithoutProof320(t, s, id)
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM reconciliation_observations WHERE claim_id=?`, id).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("invalid input recorded %d observations", count)
	}
}
