package chain

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/big"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// SignedAttemptInspection describes read-only chain evidence. It never grants
// permission to retry a transfer: absence of a receipt is not proof of absence.
type SignedAttemptInspection struct {
	Hash         common.Hash
	BlockHash    common.Hash
	ReceiptFound bool
	Confirmed    bool
	Reverted     bool
	BlockNumber  uint64
	GasUsed      uint64
	// EffectiveGasPrice and the private receipt snapshot travel with the exact
	// canonical observation; funded recovery must never infer fees from a quote.
	EffectiveGasPrice *big.Int
	receipt6568       *types.Receipt
	ReceiptStatus     uint64
	// ReceiptEvidenceHash commits to all RPC receipt metadata, including logs,
	// across independent inspection passes. It is not a transaction hash.
	ReceiptEvidenceHash common.Hash
	Confirmations       uint64
}

// InspectSignedAttempt validates the durable signed bytes against their hash and
// expected network, then checks chain evidence without mutating claim state.
// A missing receipt deliberately returns an unresolved result, not an error or
// permission to requeue. RPC errors other than NotFound fail closed.
func InspectSignedAttempt(ctx context.Context, client ChainClient, expectedChainID int64, recordedHash common.Hash, signedBytes []byte, minConfirmations uint64) (SignedAttemptInspection, error) {
	out := SignedAttemptInspection{Hash: recordedHash}
	if ctx == nil || nilSenderDependency499(client) || expectedChainID <= 0 || minConfirmations == 0 || recordedHash == (common.Hash{}) || len(signedBytes) == 0 || len(signedBytes) > 128*1024 {
		return out, errors.New("invalid signed attempt inspection arguments")
	}
	if err := ctx.Err(); err != nil {
		return out, err
	}
	var tx types.Transaction
	if err := tx.UnmarshalBinary(signedBytes); err != nil {
		return out, fmt.Errorf("decode durable signed transaction: %w", err)
	}
	if tx.Hash() != recordedHash {
		return out, fmt.Errorf("durable transaction hash mismatch: recorded %s actual %s", recordedHash.Hex(), tx.Hash().Hex())
	}
	if tx.ChainId() == nil || tx.ChainId().Cmp(big.NewInt(expectedChainID)) != 0 || !tx.Protected() {
		return out, errors.New("durable transaction is not protected for the configured chain")
	}
	// Iter715: a matching transaction hash alone does not establish that the
	// persisted envelope carries a recoverable EVM signature. Fail before RPC.
	if _, err := types.Sender(types.LatestSignerForChainID(big.NewInt(expectedChainID)), &tx); err != nil {
		return out, fmt.Errorf("invalid durable transaction signature: %w", err)
	}
	if err := ValidateChainID(ctx, client, expectedChainID); err != nil {
		return out, err
	}
	receipt, err := client.TransactionReceipt(ctx, recordedHash)
	// Iter562: a late NotFound response cannot override a cancelled inspection.
	if ctxErr := ctx.Err(); ctxErr != nil {
		return out, ctxErr
	}
	if errors.Is(err, ethereum.NotFound) {
		// Iter748: NotFound is only unresolved evidence. Recheck the network
		// before reporting it: a provider can silently switch chains while
		// handling the receipt lookup. Never interpret this as retry permission.
		if chainErr := ValidateChainID(ctx, client, expectedChainID); chainErr != nil {
			return out, fmt.Errorf("recheck network after missing receipt: %w", chainErr)
		}
		return out, nil
	}
	if err != nil {
		return out, fmt.Errorf("lookup durable transaction receipt: %w", err)
	}
	if receipt == nil || receipt.BlockNumber == nil || !receipt.BlockNumber.IsUint64() || receipt.BlockHash == (common.Hash{}) || receipt.TxHash != recordedHash {
		return out, errors.New("incomplete or mismatched transaction receipt")
	}
	// Iter749: a receipt must describe the same EVM transaction type as the
	// durable signed envelope. A matching hash alone is insufficient evidence.
	if receipt.Type != tx.Type() {
		return out, fmt.Errorf("durable receipt transaction type mismatch: signed %d receipt %d", tx.Type(), receipt.Type)
	}
	if err := validateReceiptEvidence676(receipt, "durable-recovery"); err != nil {
		return out, fmt.Errorf("invalid durable transaction receipt: %w", err)
	}
	// Iter742: freeze the very first RPC receipt before any subsequent RPC
	// call can mutate an aliased provider buffer (including the head read).
	receipt = snapshotReceipt685(receipt)
	currentBlock, err := client.BlockNumber(ctx)
	// A provider can ignore cancellation and return a transport error or stale tip.
	if ctxErr := ctx.Err(); ctxErr != nil {
		return out, ctxErr
	}
	if err != nil {
		return out, fmt.Errorf("read chain height: %w", err)
	}
	// Iter563: never accept evidence returned after cancellation.
	if ctxErr := ctx.Err(); ctxErr != nil {
		return out, ctxErr
	}
	minedAt := receipt.BlockNumber.Uint64()
	if currentBlock < minedAt {
		return out, errors.New("receipt block exceeds current chain height")
	}
	// A receipt from an orphaned block must never authorize a durable payout
	// resolution. The production RPC client exposes canonical headers; test
	// doubles without that optional interface retain their existing contract.
	if canonical, ok := client.(CanonicalHeaderClient); ok {
		header, headerErr := canonical.HeaderByNumber(ctx, receipt.BlockNumber)
		if ctxErr := ctx.Err(); ctxErr != nil {
			return out, ctxErr
		}
		if headerErr != nil {
			return out, fmt.Errorf("read canonical block header: %w", headerErr)
		}
		if ctxErr := ctx.Err(); ctxErr != nil {
			return out, ctxErr
		}
		if !canonicalMatched6488_18(ctx, canonical, header, receipt.BlockNumber, receipt.BlockHash) {
			return out, errors.New("receipt does not belong to the canonical chain")
		}
		// Iter697: a single receipt/header observation is insufficient to certify
		// durable recovery. Re-read independently and reject a changing canonical
		// view before any confirmed/reverted evidence can be returned.
		initial := receipt
		fresh, freshErr := client.TransactionReceipt(ctx, recordedHash)
		if ctxErr := ctx.Err(); ctxErr != nil {
			return out, ctxErr
		}
		if freshErr != nil {
			return out, fmt.Errorf("recheck durable transaction receipt: %w", freshErr)
		}
		if fresh == nil || fresh.BlockNumber == nil || !fresh.BlockNumber.IsUint64() ||
			fresh.TxHash != recordedHash || fresh.BlockHash != initial.BlockHash ||
			fresh.BlockNumber.Cmp(initial.BlockNumber) != 0 || fresh.Status != initial.Status ||
			fresh.GasUsed != initial.GasUsed || fresh.CumulativeGasUsed != initial.CumulativeGasUsed ||
			fresh.TransactionIndex != initial.TransactionIndex ||
			!sameReceiptMetadata681(initial, fresh) || !sameReceiptLogs684(initial, fresh) {
			return out, errors.New("durable receipt changed during canonical inspection")
		}
		// Iter713: reject invalid event evidence on the second observation as
		// well, even if the RPC adapter reused or mutated a receipt object.
		if fresh.Type != tx.Type() {
			return out, fmt.Errorf("rechecked durable receipt transaction type mismatch: signed %d receipt %d", tx.Type(), fresh.Type)
		}
		if err := validateReceiptEvidence676(fresh, "durable-recovery"); err != nil {
			return out, fmt.Errorf("invalid rechecked durable receipt: %w", err)
		}
		// The independently validated second observation has been compared with
		// the frozen first receipt. Retain the frozen first receipt for final
		// canonical/header/receipt comparisons, not an unused second snapshot.
		freshHeader, headerErr := canonical.HeaderByNumber(ctx, new(big.Int).Set(initial.BlockNumber))
		if ctxErr := ctx.Err(); ctxErr != nil {
			return out, ctxErr
		}
		if headerErr != nil {
			return out, fmt.Errorf("recheck durable canonical header: %w", headerErr)
		}
		if !canonicalMatched6488_18(ctx, canonical, freshHeader, initial.BlockNumber, initial.BlockHash) {
			return out, errors.New("durable canonical header changed during inspection")
		}
		freshHead, headErr := client.BlockNumber(ctx)
		if ctxErr := ctx.Err(); ctxErr != nil {
			return out, ctxErr
		}
		if headErr != nil {
			return out, fmt.Errorf("recheck durable confirmation height: %w", headErr)
		}
		if freshHead < initial.BlockNumber.Uint64() || freshHead < currentBlock {
			return out, errors.New("durable confirmation height regressed during inspection")
		}
		// Iter745: the RPC endpoint may switch networks after the initial
		// chain-ID check while receipts and canonical headers are in flight.
		// Revalidate the network after the last canonical observation.
		if err := ValidateChainID(ctx, client, expectedChainID); err != nil {
			return SignedAttemptInspection{Hash: recordedHash}, fmt.Errorf("recheck durable recovery network: %w", err)
		}
		// Iter1456: the canonical block can change while the final head and
		// network identity are read. A second header check before those calls
		// does not fence a reorg that occurs during them. Re-anchor the exact
		// receipt block after both RPC operations before publishing finality.
		lastHeader, lastErr := canonical.HeaderByNumber(ctx, new(big.Int).Set(initial.BlockNumber))
		if ctxErr := ctx.Err(); ctxErr != nil {
			return out, ctxErr
		}
		if lastErr != nil {
			return out, fmt.Errorf("post-head durable canonical header: %w", lastErr)
		}
		if !canonicalMatched6488_18(ctx, canonical, lastHeader, initial.BlockNumber, initial.BlockHash) {
			return out, errors.New("durable canonical header changed after final head and chain identity")
		}
		// Iter5141: the final canonical-header RPC can itself be served by a
		// different backend/network. Recheck chain identity after that boundary,
		// then re-anchor the receipt block so a reorg during the identity query
		// cannot certify durable finality. This is read-only and fail-closed.
		if err := ValidateChainID(ctx, client, expectedChainID); err != nil {
			return SignedAttemptInspection{Hash: recordedHash}, fmt.Errorf("post-header durable recovery network: %w", err)
		}
		stableHeader, stableErr := canonical.HeaderByNumber(ctx, new(big.Int).Set(initial.BlockNumber))
		if ctxErr := ctx.Err(); ctxErr != nil {
			return SignedAttemptInspection{Hash: recordedHash}, ctxErr
		}
		if stableErr != nil {
			return SignedAttemptInspection{Hash: recordedHash}, fmt.Errorf("post-identity durable canonical header: %w", stableErr)
		}
		if !canonicalMatched6488_18(ctx, canonical, stableHeader, initial.BlockNumber, initial.BlockHash) {
			return SignedAttemptInspection{Hash: recordedHash}, errors.New("durable canonical header changed after final network identity")
		}
		// Iter5149: the direct signed-attempt path must enforce the same final
		// receipt-evidence fence as the persisted payout path. A reorg or RPC
		// backend switch can change the receipt after the last header lookup;
		// never publish resolved evidence from the earlier observation.
		lastReceipt, lastReceiptErr := client.TransactionReceipt(ctx, recordedHash)
		if ctxErr := ctx.Err(); ctxErr != nil {
			return SignedAttemptInspection{Hash: recordedHash}, ctxErr
		}
		if lastReceiptErr != nil {
			return SignedAttemptInspection{Hash: recordedHash}, fmt.Errorf("final signed recovery receipt: %w", lastReceiptErr)
		}
		if lastReceipt == nil || lastReceipt.BlockNumber == nil || !lastReceipt.BlockNumber.IsUint64() ||
			lastReceipt.BlockNumber.Cmp(initial.BlockNumber) != 0 || lastReceipt.BlockHash != initial.BlockHash ||
			lastReceipt.TxHash != recordedHash || lastReceipt.Type != tx.Type() {
			return SignedAttemptInspection{Hash: recordedHash}, errors.New("final signed recovery receipt identity changed")
		}
		if err := validateReceiptEvidence676(lastReceipt, "signed-recovery-final"); err != nil {
			return SignedAttemptInspection{Hash: recordedHash}, fmt.Errorf("invalid final signed recovery receipt: %w", err)
		}
		initialDigest, digestErr := receiptEvidenceDigest739(initial)
		if digestErr != nil {
			return SignedAttemptInspection{Hash: recordedHash}, digestErr
		}
		lastDigest, digestErr := receiptEvidenceDigest739(lastReceipt)
		if digestErr != nil {
			return SignedAttemptInspection{Hash: recordedHash}, digestErr
		}
		if lastDigest != initialDigest {
			return SignedAttemptInspection{Hash: recordedHash}, errors.New("final signed recovery receipt evidence changed")
		}
		// Iter700: an honest pending receipt must remain inspectable. Lack of
		// confirmations is not an RPC inconsistency or retry permission.
		currentBlock = freshHead
		receipt = initial
	}
	// Iter746: even pending receipts on clients without canonical-header
	// support must not be published as belonging to a network that changed
	// during the head query. This never authorizes retry or finality.
	if _, canonical := client.(CanonicalHeaderClient); !canonical {
		if err := ValidateChainID(ctx, client, expectedChainID); err != nil {
			return SignedAttemptInspection{Hash: recordedHash}, fmt.Errorf("recheck pending recovery network: %w", err)
		}
	}
	// Iter736: preserve a fingerprint of the complete validated receipt, not
	// only block/hash/gas/status. The caller must detect cross-pass changes in
	// cumulative gas, transaction index, logs and execution metadata.
	evidenceHash, digestErr := receiptEvidenceDigest739(receipt)
	if digestErr != nil {
		return SignedAttemptInspection{Hash: recordedHash}, digestErr
	}
	out.ReceiptEvidenceHash = evidenceHash
	out.ReceiptFound = true
	out.BlockNumber = minedAt
	out.BlockHash = receipt.BlockHash
	out.GasUsed = receipt.GasUsed
	if receipt.EffectiveGasPrice != nil {
		out.EffectiveGasPrice = new(big.Int).Set(receipt.EffectiveGasPrice)
	}
	out.receipt6568 = snapshotReceipt685(receipt)
	out.ReceiptStatus = receipt.Status
	// Iter574: the inclusive confirmation count must never wrap at uint64 maximum.
	if minedAt == 0 && currentBlock == math.MaxUint64 {
		return SignedAttemptInspection{Hash: recordedHash}, errors.New("chain confirmation count overflow")
	}
	out.Confirmations = currentBlock - minedAt + 1
	// Iter706-708: a receipt alone is not proof of canonical inclusion.
	// Do not certify finality with clients unable to verify block headers.
	if out.Confirmations >= minConfirmations && out.Confirmations > 0 {
		if _, ok := client.(CanonicalHeaderClient); !ok {
			return SignedAttemptInspection{Hash: recordedHash}, errors.New("canonical header verification unavailable for durable resolution")
		}
		out.Confirmed = receipt.Status == types.ReceiptStatusSuccessful
		out.Reverted = receipt.Status == types.ReceiptStatusFailed
	}
	if err := ctx.Err(); err != nil {
		return SignedAttemptInspection{Hash: recordedHash}, err
	}
	return out, nil
}
