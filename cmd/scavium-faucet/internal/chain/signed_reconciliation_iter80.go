package chain

import (
	"context"
	"errors"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// SignedAttemptInspection describes read-only chain evidence. It never grants
// permission to retry a transfer: absence of a receipt is not proof of absence.
type SignedAttemptInspection struct {
	Hash          common.Hash
	BlockHash     common.Hash
	ReceiptFound  bool
	Confirmed     bool
	Reverted      bool
	BlockNumber   uint64
	GasUsed       uint64
	Confirmations uint64
}

// InspectSignedAttempt validates the durable signed bytes against their hash and
// expected network, then checks chain evidence without mutating claim state.
// A missing receipt deliberately returns an unresolved result, not an error or
// permission to requeue. RPC errors other than NotFound fail closed.
func InspectSignedAttempt(ctx context.Context, client ChainClient, expectedChainID int64, recordedHash common.Hash, signedBytes []byte, minConfirmations uint64) (SignedAttemptInspection, error) {
	out := SignedAttemptInspection{Hash: recordedHash}
	if client == nil || expectedChainID <= 0 || minConfirmations == 0 || recordedHash == (common.Hash{}) || len(signedBytes) == 0 {
		return out, errors.New("invalid signed attempt inspection arguments")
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
	if err := ValidateChainID(ctx, client, expectedChainID); err != nil {
		return out, err
	}
	receipt, err := client.TransactionReceipt(ctx, recordedHash)
	if errors.Is(err, ethereum.NotFound) {
		return out, nil
	}
	if err != nil {
		return out, fmt.Errorf("lookup durable transaction receipt: %w", err)
	}
	if receipt == nil || receipt.BlockNumber == nil || !receipt.BlockNumber.IsUint64() || receipt.BlockHash == (common.Hash{}) || receipt.TxHash != recordedHash {
		return out, errors.New("incomplete or mismatched transaction receipt")
	}
	if receipt.Status != types.ReceiptStatusSuccessful && receipt.Status != types.ReceiptStatusFailed {
		return out, fmt.Errorf("unsupported transaction receipt status %d", receipt.Status)
	}
	currentBlock, err := client.BlockNumber(ctx)
	if err != nil {
		return out, fmt.Errorf("read chain height: %w", err)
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
		if headerErr != nil {
			return out, fmt.Errorf("read canonical block header: %w", headerErr)
		}
		if header == nil || header.Number == nil || header.Number.Cmp(receipt.BlockNumber) != 0 || header.Hash() != receipt.BlockHash {
			return out, errors.New("receipt does not belong to the canonical chain")
		}
	}
	out.ReceiptFound = true
	out.BlockNumber = minedAt
	out.BlockHash = receipt.BlockHash
	out.GasUsed = receipt.GasUsed
	out.Confirmations = currentBlock - minedAt + 1
	if out.Confirmations >= minConfirmations && out.Confirmations > 0 {
		out.Confirmed = receipt.Status == types.ReceiptStatusSuccessful
		out.Reverted = receipt.Status == types.ReceiptStatusFailed
	}
	return out, nil
}
