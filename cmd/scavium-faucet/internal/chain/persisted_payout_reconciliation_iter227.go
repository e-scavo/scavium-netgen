package chain

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/big"
	"strings"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// PersistedPayoutIdentity is the durable journal identity of a signed payout.
// It must be compared to the actual signed bytes before trusting RPC evidence.
type PersistedPayoutIdentity struct {
	TxHash        string
	SenderAddress string
	Nonce         int64
	ChainID       int64
}

// InspectPersistedPayout checks the journal identity against the actual signed
// transaction and then inspects the chain. It is read-only: neither a missing
// receipt nor a reverted receipt authorizes a retry, requeue, or broadcast.
func InspectPersistedPayout(ctx context.Context, client ChainClient, journal PersistedPayoutIdentity, signedBytes []byte, minConfirmations uint64) (SignedAttemptInspection, error) {
	var zero SignedAttemptInspection
	// Iter564: reject invalid or cancelled recovery before decoding durable evidence.
	if ctx == nil {
		return zero, errors.New("persisted payout inspection requires context")
	}
	if err := ctx.Err(); err != nil {
		return zero, err
	}
	if nilSenderDependency499(client) {
		return zero, errors.New("persisted payout inspection requires RPC client")
	}
	if len(signedBytes) == 0 || len(signedBytes) > 128*1024 {
		return zero, errors.New("invalid persisted payout payload size")
	}
	if journal.ChainID <= 0 || journal.Nonce < 0 || journal.TxHash != strings.TrimSpace(journal.TxHash) || !common.IsHexAddress(journal.SenderAddress) || journal.SenderAddress != strings.TrimSpace(journal.SenderAddress) || len(journal.TxHash) != 66 || !strings.HasPrefix(journal.TxHash, "0x") {
		return zero, errors.New("invalid persisted payout journal identity")
	}
	for _, c := range journal.TxHash[2:] {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return zero, errors.New("invalid persisted payout hash")
		}
	}
	var signed types.Transaction
	if err := signed.UnmarshalBinary(signedBytes); err != nil {
		return zero, fmt.Errorf("decode persisted payout: %w", err)
	}
	if signed.Hash() != common.HexToHash(journal.TxHash) {
		return zero, errors.New("persisted payout hash mismatch")
	}
	if signed.ChainId() == nil || signed.ChainId().Cmp(big.NewInt(journal.ChainID)) != 0 || !signed.Protected() {
		return zero, errors.New("persisted payout chain mismatch")
	}
	if signed.Nonce() != uint64(journal.Nonce) {
		return zero, errors.New("persisted payout nonce mismatch")
	}
	sender, err := types.Sender(types.LatestSignerForChainID(big.NewInt(journal.ChainID)), &signed)
	if err != nil {
		return zero, fmt.Errorf("recover persisted payout signer: %w", err)
	}
	if sender != common.HexToAddress(journal.SenderAddress) {
		return zero, errors.New("persisted payout sender mismatch")
	}
	result, err := InspectSignedAttempt(ctx, client, journal.ChainID, signed.Hash(), signedBytes, minConfirmations)
	if err != nil {
		return zero, err
	}
	if !result.ReceiptFound {
		return result, nil
	}
	// Iter243: a receipt can be reorganized while RPC requests are in flight.
	// Re-read its canonical header before exposing the observation to recovery.
	if canonical, ok := client.(CanonicalHeaderClient); ok {
		// Iter733: isolate the first post-inspection receipt from mutable RPC
		// buffers before any further provider calls.
		first, firstErr := client.TransactionReceipt(ctx, signed.Hash())
		if ctxErr := ctx.Err(); ctxErr != nil {
			return zero, ctxErr
		}
		if firstErr != nil {
			return zero, fmt.Errorf("read persisted payout verification receipt: %w", firstErr)
		}
		if first == nil || first.BlockNumber == nil || !first.BlockNumber.IsUint64() || first.BlockNumber.Uint64() != result.BlockNumber || first.BlockHash != result.BlockHash || first.TxHash != signed.Hash() || first.Status != result.ReceiptStatus || first.GasUsed != result.GasUsed {
			return zero, errors.New("persisted payout verification receipt differs from inspection")
		}
		if err := validateReceiptEvidence676(first, "persisted-payout-verification"); err != nil {
			return zero, fmt.Errorf("invalid persisted payout verification receipt: %w", err)
		}
		first = snapshotReceipt685(first)
		// Iter740: the first post-inspection observation must match the full
		// validated receipt, not merely its hash, status and gas usage.
		firstDigest, digestErr := receiptEvidenceDigest739(first)
		if digestErr != nil {
			return zero, digestErr
		}
		if result.ReceiptEvidenceHash == (common.Hash{}) || firstDigest != result.ReceiptEvidenceHash {
			return zero, errors.New("persisted payout receipt evidence changed after initial inspection")
		}
		header, headerErr := canonical.HeaderByNumber(ctx, new(big.Int).SetUint64(result.BlockNumber))
		// Iter824: a provider can ignore cancellation and return an unrelated
		// transport error. Never mask cancellation or publish stale evidence.
		if ctxErr := ctx.Err(); ctxErr != nil {
			return zero, ctxErr
		}
		if headerErr != nil {
			return zero, fmt.Errorf("recheck canonical payout header: %w", headerErr)
		}
		if ctxErr := ctx.Err(); ctxErr != nil {
			return zero, ctxErr
		}
		if header == nil || header.Number == nil || !header.Number.IsUint64() || header.Number.Uint64() != result.BlockNumber || header.Hash() != result.BlockHash {
			return zero, errors.New("canonical payout header changed during inspection")
		}
		// Iter565: a canonical header alone is insufficient if the receipt
		// changes between observations (for example during a reorganization).
		// Never expose a resolved payout based on inconsistent RPC evidence.
		second, receiptErr := client.TransactionReceipt(ctx, signed.Hash())
		if ctxErr := ctx.Err(); ctxErr != nil {
			return zero, ctxErr
		}
		if receiptErr != nil {
			return zero, fmt.Errorf("recheck persisted payout receipt: %w", receiptErr)
		}
		if second == nil || second.BlockNumber == nil || !second.BlockNumber.IsUint64() || second.BlockNumber.Uint64() != result.BlockNumber || second.BlockHash != result.BlockHash || second.TxHash != signed.Hash() || second.Status != result.ReceiptStatus || second.GasUsed != result.GasUsed ||
			second.CumulativeGasUsed != first.CumulativeGasUsed || second.TransactionIndex != first.TransactionIndex ||
			!sameReceiptMetadata681(first, second) || !sameReceiptLogs684(first, second) {
			return zero, errors.New("persisted payout receipt changed during inspection")
		}
		// Iter740: independently fingerprint the final receipt before accepting
		// the canonical header and confirmation depth.
		secondDigest, digestErr := receiptEvidenceDigest739(second)
		if digestErr != nil {
			return zero, digestErr
		}
		if secondDigest != result.ReceiptEvidenceHash {
			return zero, errors.New("persisted payout final receipt evidence differs from initial inspection")
		}
		// Iter734: validate the later receipt independently, not only its
		// equality with the frozen first observation.
		if err := validateReceiptEvidence676(second, "persisted-payout-recheck"); err != nil {
			return zero, fmt.Errorf("invalid persisted payout rechecked receipt: %w", err)
		}
		// Iter569: the RPC endpoint can switch networks while receipt evidence is
		// being read. Do not resolve the durable attempt on stale network identity.
		if err := ValidateChainID(ctx, client, journal.ChainID); err != nil {
			return zero, fmt.Errorf("recheck persisted payout chain: %w", err)
		}
		// Iter570: anchor the final receipt observation to a fresh canonical
		// header; an intervening reorg must not authorize durable resolution.
		finalHeader, finalErr := canonical.HeaderByNumber(ctx, new(big.Int).SetUint64(result.BlockNumber))
		if ctxErr := ctx.Err(); ctxErr != nil {
			return zero, ctxErr
		}
		if finalErr != nil {
			return zero, fmt.Errorf("final canonical payout header: %w", finalErr)
		}
		if finalHeader == nil || finalHeader.Number == nil || !finalHeader.Number.IsUint64() || finalHeader.Number.Uint64() != result.BlockNumber || finalHeader.Hash() != result.BlockHash {
			return zero, errors.New("canonical payout header changed after receipt recheck")
		}
		// Iter571: confirmation depth is time-sensitive. Re-read the tip after
		// the final canonical evidence, rather than trusting an earlier height.
		finalHeight, heightErr := client.BlockNumber(ctx)
		if ctxErr := ctx.Err(); ctxErr != nil {
			return zero, ctxErr
		}
		if heightErr != nil {
			return zero, fmt.Errorf("final payout chain height: %w", heightErr)
		}
		if finalHeight < result.BlockNumber {
			return zero, errors.New("final payout chain height below receipt block")
		}
		// Iter575: inclusive depth at genesis with uint64 max tip overflows.
		if result.BlockNumber == 0 && finalHeight == math.MaxUint64 {
			return zero, errors.New("final payout confirmation count overflow")
		}
		finalConfirmations := finalHeight - result.BlockNumber + 1
		if finalConfirmations < result.Confirmations {
			// Iter572: never publish a confirmation based on a stale higher tip.
			// The inspection must be repeated against a stable chain snapshot.
			return zero, errors.New("payout confirmation depth decreased during inspection")
		}
		// Iter577: the endpoint may switch networks while the final tip is read.
		// Refuse to publish evidence from two different chains.
		if err := ValidateChainID(ctx, client, journal.ChainID); err != nil {
			return zero, fmt.Errorf("final payout chain identity: %w", err)
		}
		// Iter578: the canonical block may reorganize during the final tip
		// request. Check the header once more before publishing evidence.
		lastHeader, lastErr := canonical.HeaderByNumber(ctx, new(big.Int).SetUint64(result.BlockNumber))
		if ctxErr := ctx.Err(); ctxErr != nil {
			return zero, ctxErr
		}
		if lastErr != nil {
			return zero, fmt.Errorf("post-height canonical payout header: %w", lastErr)
		}
		if lastHeader == nil || lastHeader.Number == nil || !lastHeader.Number.IsUint64() || lastHeader.Number.Uint64() != result.BlockNumber || lastHeader.Hash() != result.BlockHash {
			return zero, errors.New("canonical payout header changed after final height")
		}
		// Iter5136: the last header lookup is itself an RPC boundary. A
		// provider may switch networks while serving it. Revalidate the chain
		// identity and then re-anchor the receipt block once more; otherwise
		// a confirmed journal could be published from mixed networks.
		if err := ValidateChainID(ctx, client, journal.ChainID); err != nil {
			return zero, fmt.Errorf("post-header payout chain identity: %w", err)
		}
		stableHeader, stableErr := canonical.HeaderByNumber(ctx, new(big.Int).SetUint64(result.BlockNumber))
		if ctxErr := ctx.Err(); ctxErr != nil {
			return zero, ctxErr
		}
		if stableErr != nil {
			return zero, fmt.Errorf("post-identity canonical payout header: %w", stableErr)
		}
		if stableHeader == nil || stableHeader.Number == nil || !stableHeader.Number.IsUint64() || stableHeader.Number.Uint64() != result.BlockNumber || stableHeader.Hash() != result.BlockHash {
			return zero, errors.New("canonical payout header changed after final network identity")
		}
		// Iter5145: a canonical header alone cannot guarantee that the receipt
		// remained stable after the final identity and header RPC boundaries.
		// Verify the complete evidence fingerprint one last time. In particular,
		// a late receipt disappearance or log mutation must fail closed rather
		// than resolving a durable payment from a stale earlier observation.
		lastReceipt, lastReceiptErr := client.TransactionReceipt(ctx, signed.Hash())
		if ctxErr := ctx.Err(); ctxErr != nil {
			return zero, ctxErr
		}
		if lastReceiptErr != nil {
			return zero, fmt.Errorf("final payout receipt verification: %w", lastReceiptErr)
		}
		if lastReceipt == nil || lastReceipt.BlockNumber == nil || !lastReceipt.BlockNumber.IsUint64() ||
			lastReceipt.BlockNumber.Uint64() != result.BlockNumber || lastReceipt.BlockHash != result.BlockHash ||
			lastReceipt.TxHash != signed.Hash() || lastReceipt.Type != signed.Type() {
			return zero, errors.New("final payout receipt identity changed")
		}
		if err := validateReceiptEvidence676(lastReceipt, "persisted-payout-final"); err != nil {
			return zero, fmt.Errorf("invalid final payout receipt: %w", err)
		}
		lastDigest, digestErr := receiptEvidenceDigest739(lastReceipt)
		if digestErr != nil {
			return zero, digestErr
		}
		if lastDigest != result.ReceiptEvidenceHash {
			return zero, errors.New("final payout receipt evidence changed after canonical inspection")
		}
		result.Confirmations = finalConfirmations
		result.Confirmed = finalConfirmations >= minConfirmations && result.ReceiptStatus == types.ReceiptStatusSuccessful
		result.Reverted = finalConfirmations >= minConfirmations && result.ReceiptStatus == types.ReceiptStatusFailed
	}
	// Iter576: never publish a resolved observation after late cancellation.
	if err := ctx.Err(); err != nil {
		return zero, err
	}
	return result, nil
}
