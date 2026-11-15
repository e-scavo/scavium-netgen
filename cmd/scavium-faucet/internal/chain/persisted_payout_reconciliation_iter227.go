package chain

import (
	"context"
	"errors"
	"fmt"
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
		header, headerErr := canonical.HeaderByNumber(ctx, new(big.Int).SetUint64(result.BlockNumber))
		if headerErr != nil {
			return zero, fmt.Errorf("recheck canonical payout header: %w", headerErr)
		}
		if header == nil || header.Number == nil || !header.Number.IsUint64() || header.Number.Uint64() != result.BlockNumber || header.Hash() != result.BlockHash {
			return zero, errors.New("canonical payout header changed during inspection")
		}
	}
	return result, nil
}
