package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// TestRecovery906InsufficientDepthSurvivesPhysicalRestart checks that a
// canonical but insufficiently deep receipt cannot be promoted by a restart.
// Once the same transaction reaches the required depth, only one durable proof
// may be written and a second restart cannot cause a rebroadcast.
func TestRecovery906InsufficientDepthSurvivesPhysicalRestart(t *testing.T) {
	ctx := context.Background()
	seed, claim := setupSendingRPC235(t)
	var path, hash string
	if err := seed.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	if err := seed.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	if err := seed.Close(); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	receipt := &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}
	for _, tc := range []struct {
		name    string
		height  uint64
		success bool
	}{
		{"one-confirmation", 100, false},
		{"two-confirmations", 101, false},
		{"three-confirmations", 102, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, err := Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			rpc := &reconciliationRPC86{chainID: 31337, height: tc.height, header: header, receipt: receipt}
			cb := s.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{Client: rpc, MinConfirmations: 3, Owner: "depth-906-" + tc.name, LeaseTTL: 15 * time.Second, MaxClaims: 1})
			err = cb(ctx)
			if tc.success && err != nil {
				t.Fatalf("mature receipt rejected: %v", err)
			}
			if !tc.success && err == nil {
				t.Fatal("immature receipt accepted")
			}
			if !tc.success {
				assertPendingWithoutProof320(t, s, claim)
			}
			if rpc.sends != 0 {
				t.Fatalf("recovery rebroadcast %d times", rpc.sends)
			}
			var proofs int
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil {
				t.Fatal(err)
			}
			expected := 0
			if tc.success {
				expected = 1
			}
			if proofs != expected {
				t.Fatalf("proofs=%d expected=%d", proofs, expected)
			}
		})
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	var proofs int
	if err := reopened.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil {
		t.Fatal(err)
	}
	if proofs != 1 {
		t.Fatalf("proof count after restart=%d", proofs)
	}
}
