package main

import (
	"context"
	"errors"
	"math/big"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// inspectDetachedJournal6444 validates the SINGLE signed journal that survived
// without a durable broadcast marker. No chain lookup is allowed if the chain,
// claim lifecycle, journal or inventory are ambiguous. This is diagnostic only:
// absence of the marker never authorizes payout or journal resolution.
func inspectDetachedJournal6444(ctx context.Context, s *sqlite.Store, report Report6410, expectedChain int64) Report6410 {
	if report.Status != "unresolved_signed" || report.MarkerPresent || report.UnresolvedSigned != 1 {
		return report
	}
	attempts, err := s.ListUnresolvedSignedAttempts(ctx)
	if err != nil || len(attempts) != 1 || attempts[0].ChainID != expectedChain {
		return report
	}
	inventory, err := s.InspectSendingRecoveryEvidence(ctx)
	if err != nil || len(inventory) != 1 {
		return report
	}
	entry := inventory[0]
	a := attempts[0]
	if entry.ClaimID != a.ClaimID || entry.Classification != sqlite.SendingUnresolvedJournal ||
		entry.UnresolvedSignedAttemptCount != 1 || entry.UnresolvedAttempt == nil ||
		entry.UnresolvedAttempt.TxHash != a.Hash.Hex() || entry.UnresolvedAttempt.ChainID != a.ChainID ||
		entry.UnresolvedAttempt.Nonce < 0 || uint64(entry.UnresolvedAttempt.Nonce) != a.Nonce ||
		!common.IsHexAddress(entry.UnresolvedAttempt.SenderAddress) || common.HexToAddress(entry.UnresolvedAttempt.SenderAddress) != a.Sender {
		return report
	}
	report.ClaimID = a.ClaimID
	report.TxHash = a.Hash.Hex()
	report.JournalChainID = a.ChainID
	report.JournalVerified = true
	return report
}

func detachedIdentityMatches6444(ctx context.Context, filename string, initial Report6410) bool {
	current, err := inspect6410(ctx, filename, initial.JournalChainID)
	return errors.Is(err, ErrManualReview6410) && current.Status == "unresolved_signed" &&
		!current.MarkerPresent && current.UnresolvedSigned == 1 && current.JournalVerified &&
		initial.ClaimID == current.ClaimID && initial.TxHash == current.TxHash && initial.JournalChainID == current.JournalChainID
}

// observeDetachedJournalRPC6444 observes ONLY the validated, still-unresolved
// signed hash. It cannot broadcast, write SQLite or release a marker, and it
// returns ErrManualReview6410 for every result, including canonical success.
func observeDetachedJournalRPC6444(ctx context.Context, filename string, base Report6410, rpc recoveryRPCReader6417, min uint64) (Report6410, error) {
	result := base
	result.RPC = &RecoveryRPCObservation6417{Status: "rpc_unverified"}
	if ctx == nil || rpc == nil || min == 0 || base.Status != "unresolved_signed" ||
		base.MarkerPresent || base.UnresolvedSigned != 1 || !base.JournalVerified || base.TxHash == "" || base.JournalChainID <= 0 {
		return result, ErrManualReview6410
	}
	if !detachedIdentityMatches6444(ctx, filename, base) {
		result.RPC.Status = "durable_evidence_changed"
		return result, ErrManualReview6410
	}
	chainID, err := rpc.ChainID(ctx)
	if err != nil || chainID == nil || chainID.Cmp(big.NewInt(base.JournalChainID)) != 0 {
		return result, ErrManualReview6410
	}
	hash := common.HexToHash(base.TxHash)
	receipt, receiptErr := rpc.TransactionReceipt(ctx, hash)
	if ctx.Err() != nil {
		return result, ErrManualReview6410
	}
	if !detachedIdentityMatches6444(ctx, filename, base) {
		result.RPC.Status = "durable_evidence_changed"
		return result, ErrManualReview6410
	}
	if errors.Is(receiptErr, ethereum.NotFound) {
		result.RPC.Status = "receipt_not_found"
		return result, ErrManualReview6410
	}
	if receiptErr != nil || receipt == nil || receipt.TxHash != hash || receipt.BlockNumber == nil || receipt.BlockNumber.Sign() <= 0 || !receipt.BlockNumber.IsUint64() || receipt.BlockHash == (common.Hash{}) {
		return result, ErrManualReview6410
	}
	result.RPC.ReceiptFound = true
	result.RPC.Successful = receipt.Status == types.ReceiptStatusSuccessful
	result.RPC.ReceiptBlock = receipt.BlockNumber.Uint64()
	result.RPC.ReceiptBlockHash = receipt.BlockHash.Hex()
	head, err := rpc.BlockNumber(ctx)
	if err != nil || result.RPC.ReceiptBlock > head {
		return result, ErrManualReview6410
	}
	header, err := rpc.HeaderByNumber(ctx, receipt.BlockNumber)
	if err != nil || header == nil || header.Number == nil || header.Number.Cmp(receipt.BlockNumber) != 0 {
		return result, ErrManualReview6410
	}
	canonical, canonicalErr := chain.MatchCanonicalHeader6488_18(ctx, rpc, header, receipt.BlockNumber, receipt.BlockHash)
	if canonicalErr != nil {
		return result, ErrManualReview6410
	}
	result.RPC.Canonical = canonical
	if result.RPC.Canonical {
		result.RPC.Confirmations = head - result.RPC.ReceiptBlock + 1
		result.RPC.MeetsConfirmations = result.RPC.Confirmations >= min
	}
	// Detect rollback during the observation before reporting deep canonicality.
	finalHead, err := rpc.BlockNumber(ctx)
	if err != nil || finalHead < head || ctx.Err() != nil {
		result.RPC.Status = "rpc_unverified"
		return result, ErrManualReview6410
	}
	// Iter6455/PX6.1: sampling the canonical header once cannot prove the
	// receipt stayed on that fork across the RPC roundtrip. Reorgs may keep
	// the head height unchanged. Before a positive classification, re-read
	// BOTH the signed hash receipt and the canonical header at its height.
	// Never convert a changing observation into a corroborated success.
	if result.RPC.Canonical {
		again, receiptErr := rpc.TransactionReceipt(ctx, hash)
		if receiptErr != nil || again == nil || again.TxHash != receipt.TxHash ||
			again.BlockNumber == nil || again.BlockNumber.Cmp(receipt.BlockNumber) != 0 ||
			again.BlockHash != receipt.BlockHash || again.Status != receipt.Status ||
			again.GasUsed != receipt.GasUsed || again.TransactionIndex != receipt.TransactionIndex || ctx.Err() != nil {
			return invalidateDetachedCanonical6455(result), ErrManualReview6410
		}
		againHeader, headerErr := rpc.HeaderByNumber(ctx, receipt.BlockNumber)
		if headerErr != nil || ctx.Err() != nil {
			return invalidateDetachedCanonical6455(result), ErrManualReview6410
		}
		againCanonical, canonicalErr := chain.MatchCanonicalHeader6488_18(ctx, rpc, againHeader, receipt.BlockNumber, receipt.BlockHash)
		if canonicalErr != nil || !againCanonical || ctx.Err() != nil {
			return invalidateDetachedCanonical6455(result), ErrManualReview6410
		}
	}
	if !detachedIdentityMatches6444(ctx, filename, base) {
		result.RPC.Status = "durable_evidence_changed"
		return result, ErrManualReview6410
	}
	switch {
	case !result.RPC.Canonical:
		result.RPC.Status = "noncanonical_receipt"
	case !result.RPC.Successful:
		result.RPC.Status = "failed_receipt_observed"
	default:
		result.RPC.Status = "canonical_receipt_observed"
	}
	return result, ErrManualReview6410
}

// corroborateDetachedJournalRPC6445 requires independent same-genesis readers
// and identical transaction observations. Both paths remain read-only.
func corroborateDetachedJournalRPC6445(ctx context.Context, filename string, base Report6410, first, second recoveryRPCReader6417, min uint64) (Report6410, error) {
	result := base
	result.RPC = &RecoveryRPCObservation6417{Status: "rpc_unverified"}
	if ctx == nil || first == nil || second == nil || min == 0 || !base.JournalVerified || base.Status != "unresolved_signed" {
		return result, ErrManualReview6410
	}
	checkGenesis := func(r recoveryRPCReader6417) (common.Hash, bool) {
		chainID, err := r.ChainID(ctx)
		if err != nil || chainID == nil || chainID.Cmp(big.NewInt(base.JournalChainID)) != 0 {
			return common.Hash{}, false
		}
		genesis, err := r.HeaderByNumber(ctx, big.NewInt(0))
		if err != nil || genesis == nil || genesis.Number == nil || genesis.Number.Sign() != 0 {
			return common.Hash{}, false
		}
		hash, err := chain.PublishedCanonicalHeaderHash6488_18(ctx, r, genesis)
		return hash, err == nil
	}
	a, okA := checkGenesis(first)
	b, okB := checkGenesis(second)
	if !okA || !okB {
		return result, ErrManualReview6410
	}
	if a != b {
		result.RPC.Status = "rpc_disagreement"
		return result, ErrManualReview6410
	}
	left, leftErr := observeDetachedJournalRPC6444(ctx, filename, base, first, min)
	right, rightErr := observeDetachedJournalRPC6444(ctx, filename, base, second, min)
	if left.RPC == nil || right.RPC == nil || !errors.Is(leftErr, ErrManualReview6410) || !errors.Is(rightErr, ErrManualReview6410) {
		return result, ErrManualReview6410
	}
	if left.RPC.Status == "durable_evidence_changed" || right.RPC.Status == "durable_evidence_changed" {
		result.RPC.Status = "durable_evidence_changed"
		return result, ErrManualReview6410
	}
	if left.RPC.Status == "rpc_unverified" || right.RPC.Status == "rpc_unverified" {
		return result, ErrManualReview6410
	}
	result = left
	result.RPC.SecondaryStatus = right.RPC.Status
	if left.RPC.Status != right.RPC.Status || left.RPC.ReceiptFound != right.RPC.ReceiptFound ||
		left.RPC.Canonical != right.RPC.Canonical || left.RPC.Successful != right.RPC.Successful ||
		left.RPC.ReceiptBlock != right.RPC.ReceiptBlock || left.RPC.ReceiptBlockHash != right.RPC.ReceiptBlockHash ||
		left.RPC.MeetsConfirmations != right.RPC.MeetsConfirmations {
		result.RPC.Status = "rpc_disagreement"
		result.RPC.Corroborated = false
		return result, ErrManualReview6410
	}
	if right.RPC.Confirmations < result.RPC.Confirmations {
		result.RPC.Confirmations = right.RPC.Confirmations
	}
	result.RPC.Corroborated = result.RPC.Status == "canonical_receipt_observed" && result.RPC.MeetsConfirmations
	return result, ErrManualReview6410
}

// invalidateDetachedCanonical6455 discards stale positive evidence when a
// read-only RPC sample changes during the incident inspection.
func invalidateDetachedCanonical6455(result Report6410) Report6410 {
	if result.RPC != nil {
		result.RPC.Status = "rpc_unverified"
		result.RPC.Canonical = false
		result.RPC.Corroborated = false
		result.RPC.MeetsConfirmations = false
		result.RPC.Confirmations = 0
	}
	return result
}
