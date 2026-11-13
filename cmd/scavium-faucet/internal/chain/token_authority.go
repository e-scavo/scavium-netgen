package chain

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"time"
	"unicode/utf8"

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
	Name       string
	Symbol     string
	Decimals   uint8
	VerifiedAt time.Time
}

// VerifyERC20Owner returns evidence only for a positive, unambiguous owner()
// match on a non-proxy contract at a confirmation-delayed block. Errors mean
// manual review, not permission to auto-approve.
func VerifyERC20Owner(ctx context.Context, rpc AuthorityReader, chainID int64, contract, signer common.Address, confirmations uint64) (AuthorityEvidence, error) {
	if err := ctx.Err(); err != nil {
		return AuthorityEvidence{}, err
	}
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
	// A successful owner() call is not sufficient to prove this is an ERC20.
	// Require canonical, bounded ERC20 metadata at the same confirmed block.
	name, err := readERC20String(ctx, rpc, contract, at, "name()")
	if err != nil {
		return AuthorityEvidence{}, fmt.Errorf("token name: %w", err)
	}
	symbol, err := readERC20String(ctx, rpc, contract, at, "symbol()")
	if err != nil {
		return AuthorityEvidence{}, fmt.Errorf("token symbol: %w", err)
	}
	decimals, err := readERC20Decimals(ctx, rpc, contract, at)
	if err != nil {
		return AuthorityEvidence{}, fmt.Errorf("token decimals: %w", err)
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
	// Some RPC implementations may return a response after context cancellation.
	// Never turn such a response into authorization evidence.
	if err := ctx.Err(); err != nil {
		return AuthorityEvidence{}, err
	}
	return AuthorityEvidence{ChainID: chainID, Block: block, Contract: contract, Signer: signer, Owner: owner, Mechanism: "owner()", Name: name, Symbol: symbol, Decimals: decimals, VerifiedAt: time.Now().UTC()}, nil
}

// readERC20String accepts canonical ABI dynamic strings only; legacy bytes32
// metadata is intentionally routed to manual review rather than guessed.
func readERC20String(ctx context.Context, rpc AuthorityReader, contract common.Address, at *big.Int, method string) (string, error) {
	selector := crypto.Keccak256([]byte(method))[:4]
	out, err := rpc.CallContract(ctx, ethereum.CallMsg{To: &contract, Data: selector}, at)
	if err != nil {
		return "", err
	}
	if len(out) < 96 || len(out) > 4160 || len(out)%32 != 0 {
		return "", errors.New("invalid metadata ABI length")
	}
	if new(big.Int).SetBytes(out[:32]).Cmp(big.NewInt(32)) != 0 {
		return "", errors.New("noncanonical metadata offset")
	}
	length := new(big.Int).SetBytes(out[32:64])
	if !length.IsUint64() || length.Uint64() == 0 || length.Uint64() > 256 {
		return "", errors.New("invalid metadata string length")
	}
	n := int(length.Uint64())
	padded := (n + 31) / 32 * 32
	if len(out) != 64+padded {
		return "", errors.New("noncanonical metadata padding")
	}
	for _, b := range out[64+n:] {
		if b != 0 {
			return "", errors.New("nonzero metadata padding")
		}
	}
	value := string(out[64 : 64+n])
	if !utf8.ValidString(value) {
		return "", errors.New("invalid metadata utf8")
	}
	for _, r := range value {
		if r < 32 || r == 127 {
			return "", errors.New("control character in metadata")
		}
	}
	return value, nil
}

func readERC20Decimals(ctx context.Context, rpc AuthorityReader, contract common.Address, at *big.Int) (uint8, error) {
	selector := crypto.Keccak256([]byte("decimals()"))[:4]
	out, err := rpc.CallContract(ctx, ethereum.CallMsg{To: &contract, Data: selector}, at)
	if err != nil {
		return 0, err
	}
	if len(out) != 32 {
		return 0, errors.New("invalid decimals ABI length")
	}
	for _, b := range out[:31] {
		if b != 0 {
			return 0, errors.New("invalid decimals ABI value")
		}
	}
	if out[31] > 36 {
		return 0, errors.New("unsupported token decimals")
	}
	return out[31], nil
}
