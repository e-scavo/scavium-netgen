package main

import (
	"context"
	"errors"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

// recoveryRPCReader6417 deliberately has no SendTransaction method. A chain
// observation is diagnostic only and never grants authorization to recover,
// release a durable fence, or broadcast a transaction.
type recoveryRPCReader6417 interface {
	ChainID(context.Context) (*big.Int, error)
	TransactionReceipt(context.Context, common.Hash) (*types.Receipt, error)
	HeaderByNumber(context.Context, *big.Int) (*types.Header, error)
	BlockNumber(context.Context) (uint64, error)
}

type RecoveryRPCObservation6417 struct {
	Status             string `json:"status"`
	ReceiptFound       bool   `json:"receipt_found"`
	Canonical          bool   `json:"canonical"`
	Successful         bool   `json:"successful"`
	Confirmations      uint64 `json:"confirmations"`
	MeetsConfirmations bool   `json:"meets_confirmations"`
	ReceiptBlock       uint64 `json:"receipt_block,omitempty"`
	ReceiptBlockHash   string `json:"receipt_block_hash,omitempty"`
	Corroborated       bool   `json:"corroborated,omitempty"`
	SecondaryStatus    string `json:"secondary_status,omitempty"`
	// A positive chain observation never means that durable RPC uncertainty was
	// safely resolved. No CLI output here permits a subsequent broadcast.
}

// observeRecoveryRPC6417 binds on-chain observations to a validated, still
// pending SQLite marker. It uses the existing double-checked canonical receipt
// inspector and rereads the durable identity after the RPC request. The method
// deliberately ALWAYS returns ErrManualReview6410, even with confirmations.
func observeRecoveryRPC6417(ctx context.Context, filename string, initial Report6410, rpc recoveryRPCReader6417, minConfirmations uint64) (Report6410, error) {
	result := initial
	result.RPC = &RecoveryRPCObservation6417{Status: "rpc_unverified"}
	if ctx == nil || rpc == nil || minConfirmations == 0 {
		return result, fmt.Errorf("%w: invalid chain observer inputs", ErrManualReview6410)
	}
	if initial.Status != "verified_pending_barrier" || !initial.JournalVerified || initial.JournalChainID <= 0 || initial.TxHash == "" {
		return result, ErrManualReview6410
	}
	store, err := sqlite.OpenBroadcastRecoveryReadOnly6410(ctx, filename)
	if err != nil {
		return result, errors.Join(ErrManualReview6410, err)
	}
	defer store.Close()
	prior, err := store.InspectBroadcastRecovery(ctx)
	if err != nil {
		return result, errors.Join(ErrManualReview6410, err)
	}
	if !recoveryIdentityMatches6417(initial, prior) {
		result.RPC.Status = "durable_evidence_changed"
		return result, ErrManualReview6410
	}
	chainEvidence, chainErr := store.InspectBroadcastChainEvidence2703(ctx, rpc, minConfirmations)
	// Recheck identity after the network round trip, including the marker's
	// continued existence. A concurrent settlement invalidates this report.
	after, checkErr := store.InspectBroadcastRecovery(ctx)
	if checkErr != nil || !recoveryIdentityMatches6417(initial, after) {
		result.RPC.Status = "durable_evidence_changed"
		return result, ErrManualReview6410
	}
	if chainErr != nil {
		if errors.Is(chainErr, ethereum.NotFound) {
			result.RPC.Status = "receipt_not_found"
			return result, ErrManualReview6410
		}
		return result, errors.Join(ErrManualReview6410, fmt.Errorf("RPC evidence not verified: %w", chainErr))
	}
	result.RPC.ReceiptFound = chainEvidence.ReceiptFound
	result.RPC.Canonical = chainEvidence.Canonical
	result.RPC.Successful = chainEvidence.Successful
	result.RPC.Confirmations = chainEvidence.Confirmations
	result.RPC.MeetsConfirmations = chainEvidence.FinalitySatisfied
	result.RPC.ReceiptBlock = chainEvidence.ReceiptBlockNumber
	if chainEvidence.ReceiptBlockHash != (common.Hash{}) {
		result.RPC.ReceiptBlockHash = chainEvidence.ReceiptBlockHash.Hex()
	}
	switch {
	case !chainEvidence.ReceiptFound:
		result.RPC.Status = "receipt_not_found"
	case !chainEvidence.Canonical:
		result.RPC.Status = "noncanonical_receipt"
	case !chainEvidence.Successful:
		result.RPC.Status = "failed_receipt_observed"
	default:
		result.RPC.Status = "canonical_receipt_observed"
	}
	return result, ErrManualReview6410
}

func recoveryIdentityMatches6417(initial Report6410, ev sqlite.BroadcastRecoveryEvidence) bool {
	return initial.ClaimID == ev.ClaimID && initial.TxHash == ev.Hash.Hex() &&
		ev.JournalPending && ev.ClaimSending && ev.JournalVerified && ev.JournalChainID == initial.JournalChainID
}
