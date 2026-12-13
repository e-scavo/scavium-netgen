package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Iter1869-1870: a one-shot operator must not acknowledge an orphaned receipt;
// a subsequent independently leased operator can resolve only the replacement
// canonical receipt. The original signed journal must never be rebroadcast.
func TestIter1869OneShotReorgThenCanonicalSuccessor(t *testing.T) {
	s, claim := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	old := &types.Header{Number: big.NewInt(100)}
	replacement := &types.Header{Number: big.NewInt(100), Extra: []byte("replacement-1869")}
	rpc := &reconciliationRPC86{chainID: 31337, height: 110, header: replacement, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: old.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	result, err := s.ReconcileConfirmedSignedTransactionsOnce345(ctx, rpc, 3, "orphaned-1869", 10*time.Second, 1)
	if err == nil && result.Resolved != 0 {
		t.Fatalf("orphaned receipt resolved: %+v", result)
	}
	assertPendingWithoutProof320(t, s, claim)
	if rpc.sends != 0 {
		t.Fatal("orphaned recovery rebroadcast")
	}
	rpc.receipt = &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: replacement.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}
	result, err = s.ReconcileConfirmedSignedTransactionsOnce345(ctx, rpc, 3, "canonical-1870", 10*time.Second, 1)
	if err != nil {
		t.Fatal(err)
	}
	if result.Resolved != 1 {
		t.Fatalf("canonical successor: %+v", result)
	}
	assertSingleConfirmation1076(t, s, claim)
	if rpc.sends != 0 {
		t.Fatal("canonical recovery rebroadcast")
	}
}

// Iter1871-1872: the public operator must reject immature finality without
// persisting a confirmation, then recover on a later mature canonical head.
func TestIter1871OneShotImmatureThenMatureHead(t *testing.T) {
	s, claim, rpc := recoveryFixture817(t)
	defer s.Close()
	ctx := context.Background()
	rpc.height = 101
	result, err := s.ReconcileConfirmedSignedTransactionsOnce345(ctx, rpc, 3, "immature-1871", 10*time.Second, 1)
	if err == nil && result.Resolved != 0 {
		t.Fatalf("immature receipt resolved: %+v", result)
	}
	assertPendingWithoutProof320(t, s, claim)
	rpc.height = 110
	result, err = s.ReconcileConfirmedSignedTransactionsOnce345(ctx, rpc, 3, "mature-1872", 10*time.Second, 1)
	if err != nil {
		t.Fatal(err)
	}
	if result.Resolved != 1 {
		t.Fatalf("mature receipt not resolved: %+v", result)
	}
	assertSingleConfirmation1076(t, s, claim)
	if rpc.sends != 0 {
		t.Fatal("finality recovery rebroadcast")
	}
}

// Iter1873-1874: the heartbeat operator must apply the same canonicality and
// maturity gates as the one-shot path while retaining its no-broadcast rule.
func TestIter1873RenewingReorgAndFinalityRecovery(t *testing.T) {
	s, claim, rpc := recoveryFixture817(t)
	defer s.Close()
	ctx := context.Background()
	orphan := &types.Header{Number: big.NewInt(100), Extra: []byte("orphan-1873")}
	rpc.header = orphan // the original receipt still names the old block
	result, err := s.ReconcileConfirmedSignedTransactionsRenewing348(ctx, rpc, 3, "renew-orphan-1873", time.Second, 1)
	if err == nil && result.Resolved != 0 {
		t.Fatalf("renewing accepted orphan: %+v", result)
	}
	assertPendingWithoutProof320(t, s, claim)
	rpc.header = &types.Header{Number: big.NewInt(100)}
	rpc.height = 101
	result, err = s.ReconcileConfirmedSignedTransactionsRenewing348(ctx, rpc, 3, "renew-immature-1874", time.Second, 1)
	if err == nil && result.Resolved != 0 {
		t.Fatalf("renewing accepted immature: %+v", result)
	}
	assertPendingWithoutProof320(t, s, claim)
	rpc.height = 110
	result, err = s.ReconcileConfirmedSignedTransactionsRenewing348(ctx, rpc, 3, "renew-canonical-1874", time.Second, 1)
	if err != nil {
		t.Fatal(err)
	}
	if result.Resolved != 1 {
		t.Fatalf("renewing did not resolve: %+v", result)
	}
	assertSingleConfirmation1076(t, s, claim)
	if rpc.sends != 0 {
		t.Fatal("renewing rebroadcast signed transaction")
	}
}
