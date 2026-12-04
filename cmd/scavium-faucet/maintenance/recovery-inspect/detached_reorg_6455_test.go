package main

import (
	"context"
	"errors"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// A network can reorg at the SAME height after the first canonical lookup,
// before the inspector prints a corroborated operator report.
type movingDetachedRPC6455 struct {
	recoveryRPC6417
	headerReads    int
	receiptReads   int
	changedHeader  *types.Header
	changedReceipt *types.Receipt
}

func (r *movingDetachedRPC6455) HeaderByNumber(ctx context.Context, n *big.Int) (*types.Header, error) {
	if n.Sign() != 0 {
		r.headerReads++
		if r.headerReads >= 2 && r.changedHeader != nil {
			return r.changedHeader, nil
		}
	}
	return r.recoveryRPC6417.HeaderByNumber(ctx, n)
}
func (r *movingDetachedRPC6455) TransactionReceipt(ctx context.Context, hash common.Hash) (*types.Receipt, error) {
	r.receiptReads++
	if r.receiptReads >= 2 && r.changedReceipt != nil {
		return r.changedReceipt, nil
	}
	return r.recoveryRPC6417.TransactionReceipt(ctx, hash)
}
func TestDetached6455ReorgOrReceiptDriftNeverCorroborated(t *testing.T) {
	path, header, receipt := detachedFixture6445(t)
	base, err := inspect6410(context.Background(), path, 31337)
	if !errors.Is(err, ErrManualReview6410) {
		t.Fatal(err)
	}
	genesis := &types.Header{Number: big.NewInt(0), Extra: []byte("same genesis")}
	stable := recoveryRPC6417{chainID: 31337, head: 25, header: header, receipt: receipt, genesis: genesis}
	fork := &types.Header{Number: big.NewInt(10), Extra: []byte("changed fork, same height")}
	forkedReceipt := *receipt
	forkedReceipt.BlockHash = fork.Hash()
	for _, tc := range []struct {
		name         string
		driftHeader  *types.Header
		driftReceipt *types.Receipt
	}{
		{"canonical header changes", fork, nil},
		{"receipt execution changes", nil, nil},
		{"receipt moves to fork", nil, &forkedReceipt},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rpc := &movingDetachedRPC6455{recoveryRPC6417: stable, changedHeader: tc.driftHeader, changedReceipt: tc.driftReceipt}
			// A changed execution status invalidates the apparent receipt proof.
			if tc.name == "receipt execution changes" {
				bad := *receipt
				bad.Status = types.ReceiptStatusFailed
				rpc.changedReceipt = &bad
			}
			report, err := corroborateDetachedJournalRPC6445(context.Background(), path, base, rpc, stable, 12)
			if !errors.Is(err, ErrManualReview6410) || report.RPC == nil || report.RPC.Corroborated || report.RPC.Status != "rpc_unverified" {
				t.Fatalf("reorg incorrectly corroborated: %+v %v", report.RPC, err)
			}
			if rpc.headerReads == 0 || rpc.receiptReads == 0 {
				t.Fatal("test did not inspect the changing RPC")
			}
			d := classifyOperatorDecision6429(report)
			if d.PayoutAuthorized || d.FenceReleaseAuthorized {
				t.Fatalf("unsafe decision %+v", d)
			}
		})
	}
	// Missing receipt at first observation remains explicitly unverified.
	absent := stable
	absent.receiptErr = ethereum.NotFound
	absent.receipt = nil
	got, err := observeDetachedJournalRPC6444(context.Background(), path, base, absent, 12)
	if !errors.Is(err, ErrManualReview6410) || got.RPC.Status != "receipt_not_found" {
		t.Fatalf("missing receipt %+v %v", got.RPC, err)
	}
}
