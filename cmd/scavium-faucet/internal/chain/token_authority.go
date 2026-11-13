package chain

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// AuthorityReader is backed by an operator-selected, chain-ID-validated RPC client.
// Never construct it from an endpoint supplied by a registration requester.
type AuthorityReader interface {
	ChainID(context.Context) (*big.Int, error)
	BlockNumber(context.Context) (uint64, error)
	CodeAt(context.Context, common.Address, *big.Int) ([]byte, error)
	StorageAt(context.Context, common.Address, common.Hash, *big.Int) ([]byte, error)
	CallContract(context.Context, ethereum.CallMsg, *big.Int) ([]byte, error)
}

type AuthorityEvidence struct {
	ChainID    int64
	Block      uint64
	Contract   common.Address
	Signer     common.Address
	Owner      common.Address
	Mechanism  string
	VerifiedAt time.Time
}

// VerifyERC20Owner returns evidence only for a positive, unambiguous owner()
// match on a non-proxy contract at a confirmation-delayed block. Errors mean
// manual review, not permission to auto-approve.
func VerifyERC20Owner(ctx context.Context, rpc AuthorityReader, chainID int64, contract, signer common.Address, confirmations uint64) (AuthorityEvidence, error) {
	if rpc == nil || chainID <= 0 || contract == (common.Address{}) || signer == (common.Address{}) {
		return AuthorityEvidence{}, errors.New("invalid authority verification inputs")
	}
	actual, err := rpc.ChainID(ctx)
	if err != nil {
		return AuthorityEvidence{}, fmt.Errorf("chain id: %w", err)
	}
	if actual == nil || !actual.IsInt64() || actual.Int64() != chainID {
		return AuthorityEvidence{}, errors.New("authority RPC chain mismatch")
	}
	latest, err := rpc.BlockNumber(ctx)
	if err != nil {
		return AuthorityEvidence{}, fmt.Errorf("block number: %w", err)
	}
	if latest < confirmations {
		return AuthorityEvidence{}, errors.New("insufficient confirmed blocks")
	}
	block := latest - confirmations
	at := new(big.Int).SetUint64(block)
	code, err := rpc.CodeAt(ctx, contract, at)
	if err != nil {
		return AuthorityEvidence{}, fmt.Errorf("contract code: %w", err)
	}
	if len(code) == 0 {
		return AuthorityEvidence{}, errors.New("no contract bytecode")
	}
	// Standard EIP-1967 implementation and beacon slots. A populated slot means
	// that the contract requires a separate, explicitly reviewed proxy policy.
	for _, slot := range []string{"eip1967.proxy.implementation", "eip1967.proxy.beacon"} {
		hash := crypto.Keccak256Hash([]byte(slot))
		key := new(big.Int).Sub(hash.Big(), big.NewInt(1))
		raw, e := rpc.StorageAt(ctx, contract, common.BigToHash(key), at)
		if e != nil {
			return AuthorityEvidence{}, fmt.Errorf("proxy inspection: %w", e)
		}
		if new(big.Int).SetBytes(raw).Sign() != 0 {
			return AuthorityEvidence{}, errors.New("proxy authority requires manual review")
		}
	}
	// EIP-1167 minimal proxies delegate execution to another contract.
	if len(code) >= 45 {
		prefix := common.FromHex("0x363d3d373d3d3d363d73")
		for i := 0; i+45 <= len(code); i++ {
			if string(code[i:i+len(prefix)]) == string(prefix) {
				return AuthorityEvidence{}, errors.New("minimal proxy requires manual review")
			}
		}
	}
	selector := crypto.Keccak256([]byte("owner()"))[:4]
	output, err := rpc.CallContract(ctx, ethereum.CallMsg{To: &contract, Data: selector}, at)
	if err != nil {
		return AuthorityEvidence{}, fmt.Errorf("owner call: %w", err)
	}
	if len(output) != 32 {
		return AuthorityEvidence{}, errors.New("invalid owner ABI response")
	}
	for _, b := range output[:12] {
		if b != 0 {
			return AuthorityEvidence{}, errors.New("noncanonical owner ABI response")
		}
	}
	owner := common.BytesToAddress(output[12:])
	if owner == (common.Address{}) || owner != signer {
		return AuthorityEvidence{}, errors.New("signer is not verified contract owner")
	}
	return AuthorityEvidence{ChainID: chainID, Block: block, Contract: contract, Signer: signer, Owner: owner, Mechanism: "owner()", VerifiedAt: time.Now().UTC()}, nil
}
