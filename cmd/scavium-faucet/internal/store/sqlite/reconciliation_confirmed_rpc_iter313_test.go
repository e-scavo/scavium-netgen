package sqlite

import (
	"context"
	"math"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/core/types"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"

	"github.com/ethereum/go-ethereum/common"
)

func TestFencedRPCRecoveryRejectsInvalidInput313(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "rpc-recover-313", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.InspectRecordAndResolveConfirmedFenced(ctx, nil, id, 3, *fence); err == nil {
		t.Fatal("accepted nil RPC client")
	}
	if err := s.InspectRecordAndResolveConfirmedFenced(ctx, nil, id, 0, *fence); err == nil {
		t.Fatal("accepted zero finality threshold")
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("invalid input changed payout: %s %v", status, err)
	}
}

func TestFencedConfirmationRejectsOverflow313(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "overflow-313", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	evidence := chain.SignedAttemptInspection{Hash: common.HexToHash("0x1234"), BlockHash: common.HexToHash("0x5678"), ReceiptFound: true, Confirmed: true, ReceiptStatus: 1, ReceiptEvidenceHash: common.HexToHash("0x1335"), Confirmations: 3, BlockNumber: math.MaxUint64}
	if err := s.ResolveConfirmedSignedAttemptFenced(ctx, id, 1, *fence, evidence); err == nil {
		t.Fatal("accepted block number exceeding SQLite int64")
	}
	evidence.BlockNumber = 1
	evidence.GasUsed = math.MaxUint64
	if err := s.ResolveConfirmedSignedAttemptFenced(ctx, id, 1, *fence, evidence); err == nil {
		t.Fatal("accepted gas usage exceeding SQLite int64")
	}
}

func TestFencedRPCRecoveryConfirmsCanonicalReceipt313(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "canonical-313", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	rpc := &reconciliationRPC86{chainID: 31337, height: 102, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	if err := s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, id, 3, *fence); err != nil {
		t.Fatal(err)
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil || status != "confirmed" {
		t.Fatalf("status=%q err=%v", status, err)
	}
	if rpc.sends != 0 {
		t.Fatal("RPC recovery broadcast transaction")
	}
	if err := s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, id, 3, *fence); err == nil {
		t.Fatal("duplicate recovery accepted")
	}
}

func TestFencedRPCRecoveryDoesNotResolveUnmined313(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "unmined-313", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	rpc := &reconciliationRPC86{chainID: 31337, height: 102, receiptErr: ethereum.NotFound}
	if err := s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, id, 3, *fence); err == nil {
		t.Fatal("unmined payout resolved")
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("status=%q err=%v", status, err)
	}
	if rpc.sends != 0 {
		t.Fatal("unmined recovery broadcast")
	}
}
