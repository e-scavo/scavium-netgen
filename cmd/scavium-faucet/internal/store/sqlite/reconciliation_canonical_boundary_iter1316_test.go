package sqlite

import (
	"context"
	"math/big"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
)

// Embedding only ChainClient deliberately hides the optional canonical header
// interface while retaining otherwise valid receipt and chain RPC methods.
type receiptOnlyClient1316 struct{ chain.ChainClient }

func TestCanonicalHeaderRequiredForSingleFencedRecovery1316(t *testing.T) {
	s, claim := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "canonical-1316", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	rpc := &reconciliationRPC86{chainID: 31337, height: 102, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	noHeader := receiptOnlyClient1316{ChainClient: rpc}
	err = s.InspectRecordAndResolveConfirmedFenced(ctx, noHeader, claim, 3, *fence)
	if err == nil || !strings.Contains(err.Error(), "canonical header") {
		t.Fatalf("receipt-only RPC accepted: %v", err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_observations WHERE claim_id=?`, claim).Scan(&count); err != nil || count != 0 {
		t.Fatalf("unexpected observation: %d %v", count, err)
	}
	if rpc.sends != 0 {
		t.Fatal("unexpected broadcast")
	}
	// The same RPC with canonical headers remains eligible.
	if err := s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 3, *fence); err != nil {
		t.Fatal(err)
	}
}

func TestCanonicalHeaderRequiredForRecordedResolver1317(t *testing.T) {
	s, claim := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "canonical-1317", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	rpc := &reconciliationRPC86{chainID: 31337, height: 102, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	observed, id, err := s.inspectAndRecordSendingObservationWithID(ctx, rpc, claim, 3, *fence)
	if err != nil {
		t.Fatal(err)
	}
	err = s.resolveRecordedConfirmedInspection322(ctx, receiptOnlyClient1316{ChainClient: rpc}, claim, 3, *fence, observed, id)
	if err == nil || !strings.Contains(err.Error(), "canonical header") {
		t.Fatalf("receipt-only resolver accepted: %v", err)
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("changed payout: %q %v", status, err)
	}
	if err := s.resolveRecordedConfirmedInspection322(ctx, rpc, claim, 3, *fence, observed, id); err != nil {
		t.Fatal(err)
	}
}

func TestRecordedResolverRejectsStaleFenceBeforeRPC1318(t *testing.T) {
	s, claim := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	first, err := s.AcquireReconciliationFence(ctx, "stale-1318", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	rpc := &reconciliationRPC86{chainID: 31337, height: 102, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	observed, id, err := s.inspectAndRecordSendingObservationWithID(ctx, rpc, claim, 3, *first)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.ReleaseReconciliationFence(ctx, *first); err != nil {
		t.Fatal(err)
	}
	next, err := s.AcquireReconciliationFence(ctx, "successor-1318", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if next.Generation <= first.Generation {
		t.Fatal("fence generation did not advance")
	}
	if err := s.resolveRecordedConfirmedInspection322(ctx, rpc, claim, 3, *first, observed, id); err == nil {
		t.Fatal("stale worker was accepted")
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("stale worker changed payout: %q %v", status, err)
	}
	if rpc.sends != 0 {
		t.Fatal("unexpected broadcast")
	}
}

func TestRecordedResolverRejectsMalformedFence1319(t *testing.T) {
	s, claim := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	first, err := s.AcquireReconciliationFence(ctx, "malformed-1319", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	rpc := &reconciliationRPC86{chainID: 31337, height: 102, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	observed, id, err := s.inspectAndRecordSendingObservationWithID(ctx, rpc, claim, 3, *first)
	if err != nil {
		t.Fatal(err)
	}
	invalid := *first
	invalid.Generation = 0
	if err := s.resolveRecordedConfirmedInspection322(ctx, rpc, claim, 3, invalid, observed, id); err == nil {
		t.Fatal("zero generation accepted")
	}
	invalid = *first
	invalid.Owner = " "
	if err := s.resolveRecordedConfirmedInspection322(ctx, rpc, claim, 3, invalid, observed, id); err == nil {
		t.Fatal("blank owner accepted")
	}
}
