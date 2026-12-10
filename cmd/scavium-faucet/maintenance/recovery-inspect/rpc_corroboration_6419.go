package main

import (
	"context"
	"errors"
	"math/big"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"

	"github.com/ethereum/go-ethereum/common"
)

// corroborateRecoveryRPC6419 inspects the same signed hash against two distinct
// RPC observations without granting permission to recover. A receipt is only
// corroborated when BOTH nodes agree on genesis, inclusion and execution, and
// individually pass the confirmation threshold. Any discrepancy fails closed.
func corroborateRecoveryRPC6419(ctx context.Context, filename string, base Report6410, primary, secondary recoveryRPCReader6417, min uint64) (Report6410, error) {
	report := base
	report.RPC = &RecoveryRPCObservation6417{Status: "rpc_unverified"}
	if ctx == nil || primary == nil || secondary == nil || min == 0 || base.Status != "verified_pending_barrier" {
		return report, ErrManualReview6410
	}
	matchGenesis := func(r recoveryRPCReader6417) (common.Hash, bool) {
		id, err := r.ChainID(ctx)
		if err != nil || id == nil || id.Cmp(big.NewInt(base.JournalChainID)) != 0 {
			return common.Hash{}, false
		}
		g, err := r.HeaderByNumber(ctx, big.NewInt(0))
		if err != nil || g == nil || g.Number == nil || g.Number.Sign() != 0 {
			return common.Hash{}, false
		}
		hash, err := chain.PublishedCanonicalHeaderHash6488_18(ctx, r, g)
		return hash, err == nil
	}
	one, okOne := matchGenesis(primary)
	two, okTwo := matchGenesis(secondary)
	if !okOne || !okTwo {
		report.RPC.Status = "rpc_unverified"
		return report, ErrManualReview6410
	}
	if one != two {
		report.RPC.Status = "rpc_disagreement"
		return report, ErrManualReview6410
	}
	first, firstErr := observeRecoveryRPC6417(ctx, filename, base, primary, min)
	second, secondErr := observeRecoveryRPC6417(ctx, filename, base, secondary, min)
	if first.RPC == nil || second.RPC == nil || !errors.Is(firstErr, ErrManualReview6410) || !errors.Is(secondErr, ErrManualReview6410) {
		report.RPC.Status = "rpc_unverified"
		return report, ErrManualReview6410
	}
	if first.RPC.Status == "rpc_unverified" || second.RPC.Status == "rpc_unverified" ||
		first.RPC.Status == "durable_evidence_changed" || second.RPC.Status == "durable_evidence_changed" {
		report.RPC.Status = "rpc_unverified"
		return report, ErrManualReview6410
	}
	report = first
	report.RPC.SecondaryStatus = second.RPC.Status
	// In particular, a missing receipt on one node must never be treated as
	// sufficient proof merely because the other node has confirmations.
	if first.RPC.Status != second.RPC.Status || first.RPC.Canonical != second.RPC.Canonical ||
		first.RPC.ReceiptFound != second.RPC.ReceiptFound || first.RPC.Successful != second.RPC.Successful ||
		first.RPC.ReceiptBlock != second.RPC.ReceiptBlock || first.RPC.ReceiptBlockHash != second.RPC.ReceiptBlockHash ||
		first.RPC.MeetsConfirmations != second.RPC.MeetsConfirmations {
		report.RPC.Status = "rpc_disagreement"
		report.RPC.Corroborated = false
		return report, ErrManualReview6410
	}
	// The two heads may differ slightly. We report the lower observed depth.
	if second.RPC.Confirmations < report.RPC.Confirmations {
		report.RPC.Confirmations = second.RPC.Confirmations
	}
	report.RPC.Corroborated = report.RPC.Status == "canonical_receipt_observed" && report.RPC.MeetsConfirmations
	return report, ErrManualReview6410
}
