package sqlite

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"math"
	"math/big"
	"reflect"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Every round repeats BOTH nodes, freezing complete receipt evidence before
// another RPC call. Agreement does not prove organizational independence: the
// operator selects genuinely separate providers, and the CLI rejects a shared
// host. Neither endpoint's omission or failure can be replaced by the other.
func corroborateAccountingReceipt6568(ctx context.Context, o AccountingRepairOptions6568, a accountingSnapshot6568, signed *types.Transaction, primary, secondary AccountingRPC6568) (*types.Receipt, common.Hash, error) {
	var first *types.Receipt
	var digest common.Hash
	for round := 0; round < 2; round++ {
		for node, rpc := range []AccountingRPC6568{primary, secondary} {
			r, h, err := observeAccountingReceipt6568(ctx, o, a, signed, rpc)
			if err != nil {
				return nil, common.Hash{}, fmt.Errorf("accounting RPC %d observation %d: %w", node+1, round+1, err)
			}
			if first == nil {
				first, digest = r, h
			} else if h != digest {
				return nil, common.Hash{}, errors.New("dual RPC receipt evidence disagreed or changed")
			}
		}
	}
	return first, digest, ctx.Err()
}

func observeAccountingReceipt6568(ctx context.Context, o AccountingRepairOptions6568, a accountingSnapshot6568, signed *types.Transaction, rpc AccountingRPC6568) (*types.Receipt, common.Hash, error) {
	if err := ctx.Err(); err != nil {
		return nil, common.Hash{}, err
	}
	id, err := rpc.ChainID(ctx)
	if err != nil || id == nil || id.Cmp(big.NewInt(o.ChainID)) != 0 {
		return nil, common.Hash{}, errors.New("RPC chain identity mismatch or unavailable")
	}
	networkTx, pending, err := rpc.TransactionByHash(ctx, o.TransactionHash)
	if err != nil || pending || networkTx == nil {
		return nil, common.Hash{}, errors.New("mined transaction unavailable")
	}
	b, err := networkTx.MarshalBinary()
	if err != nil || !bytes.Equal(b, a.Signed) {
		return nil, common.Hash{}, errors.New("RPC transaction differs from durable signed journal")
	}
	receipt, err := rpc.TransactionReceipt(ctx, o.TransactionHash)
	if err != nil {
		return nil, common.Hash{}, err
	}
	r, digest, err := chain.SnapshotAccountingReceipt6568(receipt)
	if err != nil {
		return nil, common.Hash{}, err
	}
	if r.Status != types.ReceiptStatusSuccessful || r.Type != signed.Type() || r.TxHash != o.TransactionHash || r.BlockHash == (common.Hash{}) || r.BlockNumber == nil || !r.BlockNumber.IsInt64() || r.BlockNumber.Int64() != a.BlockNumber || r.GasUsed != uint64(a.GasUsed) || r.GasUsed < 21000 || r.GasUsed > signed.Gas() || r.EffectiveGasPrice == nil || r.EffectiveGasPrice.Sign() <= 0 || r.EffectiveGasPrice.BitLen() > 256 || r.EffectiveGasPrice.Cmp(signed.GasFeeCap()) > 0 {
		return nil, common.Hash{}, errors.New("receipt conflicts with confirmed transaction or signed gas bounds")
	}
	block, err := rpc.CanonicalRPCBlockByNumber6488_18(ctx, new(big.Int).Set(r.BlockNumber))
	if err != nil || block.Hash != r.BlockHash || block.Header == nil || block.Header.Number == nil || block.Header.Number.Cmp(r.BlockNumber) != 0 {
		return nil, common.Hash{}, errors.New("receipt is not in published canonical block")
	}
	block.Header = types.CopyHeader(block.Header)
	switch signed.Type() {
	case types.LegacyTxType, types.AccessListTxType:
		if r.EffectiveGasPrice.Cmp(signed.GasPrice()) != 0 {
			return nil, common.Hash{}, errors.New("effective price differs from signed fixed gas price")
		}
	case types.DynamicFeeTxType:
		if block.Header.BaseFee == nil || block.Header.BaseFee.Sign() < 0 {
			return nil, common.Hash{}, errors.New("dynamic fee receipt needs canonical base fee")
		}
		price := new(big.Int).Add(block.Header.BaseFee, signed.GasTipCap())
		if price.Cmp(signed.GasFeeCap()) > 0 {
			price.Set(signed.GasFeeCap())
		}
		if r.EffectiveGasPrice.Cmp(price) != 0 {
			return nil, common.Hash{}, errors.New("effective price differs from canonical dynamic fee")
		}
	default:
		return nil, common.Hash{}, errors.New("historical accounting supports ordinary signed payouts only")
	}
	claim := domain.Claim{ID: o.ClaimID, TokenType: domain.TokenTypeERC20, TokenAddress: common.HexToAddress(a.Token.TokenAddress), Address: common.HexToAddress(a.Address)}
	claim.AmountWei, _ = new(big.Int).SetString(a.Amount, 10)
	if !chain.VerifiedERC20Transfer6562(claim, r, common.HexToAddress(a.Sender)) {
		return nil, common.Hash{}, errors.New("receipt lacks exact signed ERC20 payout event")
	}
	// Historical fixtures can omit log identity; a maintenance repair cannot.
	for _, event := range r.Logs {
		if event.TxHash != r.TxHash || event.BlockHash != r.BlockHash || event.BlockNumber != r.BlockNumber.Uint64() || event.TxIndex != r.TransactionIndex {
			return nil, common.Hash{}, errors.New("receipt log identity is incomplete or contradictory")
		}
	}
	head, err := rpc.BlockNumber(ctx)
	if err != nil || head > math.MaxInt64 || head < r.BlockNumber.Uint64() || head-r.BlockNumber.Uint64()+1 < o.MinimumConfirmations {
		return nil, common.Hash{}, errors.New("insufficient canonical receipt confirmations")
	}
	id, err = rpc.ChainID(ctx)
	if err != nil || id == nil || id.Cmp(big.NewInt(o.ChainID)) != 0 {
		return nil, common.Hash{}, errors.New("RPC chain identity changed during inspection")
	}
	// Fence a canonical change that happens while the head/chain ID is read.
	last, err := rpc.CanonicalRPCBlockByNumber6488_18(ctx, new(big.Int).Set(r.BlockNumber))
	if err != nil || last.Hash != r.BlockHash || last.Header == nil || last.Header.Number == nil || !reflect.DeepEqual(last.Header, block.Header) {
		return nil, common.Hash{}, errors.New("canonical block changed during accounting inspection")
	}
	// Match the normal recovery path's final receipt fence. A provider can
	// change receipt/log/fee evidence while serving the final header itself.
	finalReceipt, err := rpc.TransactionReceipt(ctx, o.TransactionHash)
	if err != nil {
		return nil, common.Hash{}, err
	}
	_, finalDigest, err := chain.SnapshotAccountingReceipt6568(finalReceipt)
	if err != nil || finalDigest != digest {
		return nil, common.Hash{}, errors.New("receipt changed after final canonical header")
	}
	if err = ctx.Err(); err != nil {
		return nil, common.Hash{}, err
	}
	return r, digest, nil
}
