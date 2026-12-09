// Package funding verifies one-to-one on-chain deposits for owner campaigns.
// A transaction is not credit: only a canonical, sufficiently confirmed
// transfer from the campaign owner to the active faucet distributor is credit.
package funding

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

var ErrNotConfirmed = errors.New("funding deposit not sufficiently confirmed")
var ErrInvalidDeposit = errors.New("invalid funding deposit")

// ChainReader is deliberately narrow; no SendTransaction method is exposed.
type ChainReader interface {
	ChainID(context.Context) (*big.Int, error)
	TransactionByHash(context.Context, common.Hash) (*types.Transaction, bool, error)
	TransactionReceipt(context.Context, common.Hash) (*types.Receipt, error)
	HeaderByNumber(context.Context, *big.Int) (*types.Header, error)
	BlockNumber(context.Context) (uint64, error)
}

type Evidence struct {
	TxHash      common.Hash
	CampaignID  string
	TokenID     string
	Asset       string
	Amount      *big.Int
	Owner       common.Address
	Distributor common.Address
	ChainID     int64
	BlockNumber uint64
	BlockHash   common.Hash
}

var erc20TransferSignature = crypto.Keccak256Hash([]byte("Transfer(address,address,uint256)"))

// VerifyDeposit refuses unmined, replaced, reorged, wrong-chain, sender-mismatched,
// noncanonical or contract-mismatched transfers. Only direct transfer() is
// credited; arbitrarily crafted event logs or approvals alone are insufficient.
func VerifyDeposit(ctx context.Context, rpc ChainReader, hash common.Hash, chainID int64, depth uint64, owner, distributor, token common.Address, campaignID, tokenID, asset string) (Evidence, error) {
	bad := func() (Evidence, error) { return Evidence{}, ErrInvalidDeposit }
	if ctx == nil || rpc == nil || hash == (common.Hash{}) || owner == (common.Address{}) || distributor == (common.Address{}) || chainID <= 0 || campaignID == "" || tokenID == "" || (asset != "erc20" && asset != "scv") {
		return bad()
	}
	if err := ctx.Err(); err != nil {
		return Evidence{}, err
	}
	actualChain, err := rpc.ChainID(ctx)
	if err != nil {
		return Evidence{}, err
	}
	if actualChain == nil || !actualChain.IsInt64() || actualChain.Int64() != chainID {
		return bad()
	}
	transaction, pending, err := rpc.TransactionByHash(ctx, hash)
	if err != nil {
		return Evidence{}, err
	}
	if pending || transaction == nil || transaction.Hash() != hash || transaction.To() == nil {
		return bad()
	}
	txChain := transaction.ChainId()
	if txChain == nil || !txChain.IsInt64() || txChain.Int64() != chainID {
		return bad()
	}
	signer := types.LatestSignerForChainID(big.NewInt(chainID))
	sender, err := types.Sender(signer, transaction)
	if err != nil || sender != owner {
		return bad()
	}
	receipt, err := rpc.TransactionReceipt(ctx, hash)
	if err != nil {
		return Evidence{}, err
	}
	if receipt == nil || receipt.TxHash != hash || receipt.Status != types.ReceiptStatusSuccessful || receipt.BlockNumber == nil || !receipt.BlockNumber.IsUint64() || receipt.BlockHash == (common.Hash{}) {
		return bad()
	}
	block := receipt.BlockNumber.Uint64()
	head, err := rpc.BlockNumber(ctx)
	if err != nil {
		return Evidence{}, err
	}
	if head < block || head-block < depth {
		return Evidence{}, ErrNotConfirmed
	}
	header, err := rpc.HeaderByNumber(ctx, new(big.Int).SetUint64(block))
	if err != nil {
		return Evidence{}, err
	}
	if header == nil || header.Number == nil || !header.Number.IsUint64() || header.Number.Uint64() != block || header.Hash() != receipt.BlockHash {
		return bad()
	}
	amount := new(big.Int)
	switch asset {
	case "scv":
		if *transaction.To() != distributor || transaction.Value() == nil || transaction.Value().Sign() <= 0 || len(transaction.Data()) != 0 {
			return bad()
		}
		amount.Set(transaction.Value())
	case "erc20":
		if token == (common.Address{}) || *transaction.To() != token || transaction.Value() == nil || transaction.Value().Sign() != 0 {
			return bad()
		}
		data := transaction.Data()
		if len(data) != 68 || !bytes.Equal(data[:4], []byte{0xa9, 0x05, 0x9c, 0xbb}) || !bytes.Equal(data[4:16], make([]byte, 12)) || common.BytesToAddress(data[16:36]) != distributor {
			return bad()
		}
		amount.SetBytes(data[36:68])
		if amount.Sign() <= 0 {
			return bad()
		}
		// One exactly matching Transfer event: extra matching events are rejected,
		// avoiding accidental multiple credits or misleading fee-on-transfer tokens.
		matches := 0
		for _, log := range receipt.Logs {
			if log == nil || log.Address != token || len(log.Topics) != 3 || log.Topics[0] != erc20TransferSignature || len(log.Data) != 32 {
				continue
			}
			if log.Topics[1] != common.BytesToHash(common.LeftPadBytes(owner.Bytes(), 32)) || log.Topics[2] != common.BytesToHash(common.LeftPadBytes(distributor.Bytes(), 32)) {
				continue
			}
			value := new(big.Int).SetBytes(log.Data)
			if value.Cmp(amount) != 0 {
				return bad()
			}
			matches++
		}
		if matches != 1 {
			return bad()
		}
	default:
		return bad()
	}
	if amount.Sign() <= 0 || amount.BitLen() > 256 {
		return bad()
	}
	if err := ctx.Err(); err != nil {
		return Evidence{}, err
	}
	// The canonical receipt can change during the verification window. Recheck
	// it immediately before returning to the durable writer.
	again, err := rpc.TransactionReceipt(ctx, hash)
	if err != nil {
		return Evidence{}, err
	}
	if again == nil || again.BlockHash != receipt.BlockHash || again.TxHash != receipt.TxHash || again.Status != receipt.Status || again.BlockNumber == nil || again.BlockNumber.Cmp(receipt.BlockNumber) != 0 {
		return Evidence{}, fmt.Errorf("%w: receipt changed", ErrInvalidDeposit)
	}
	return Evidence{TxHash: hash, CampaignID: campaignID, TokenID: tokenID, Asset: asset, Amount: amount, Owner: owner, Distributor: distributor, ChainID: chainID, BlockNumber: block, BlockHash: receipt.BlockHash}, nil
}
