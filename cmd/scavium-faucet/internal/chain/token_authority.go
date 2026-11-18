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

// VerifyERC20Authority applies the operator's authority policy consistently.
// An Ownable match takes precedence; an explicitly configured AccessControl
// role is a fallback. The role is never supplied by the registering wallet.
// Both mechanisms fail closed and use the same trusted RPC and confirmations.
func VerifyERC20Authority(ctx context.Context, rpc AuthorityReader, chainID int64, contract, signer common.Address, confirmations uint64, operatorRole common.Hash) (AuthorityEvidence, error) {
	// Resolve the trusted chain and confirmed block exactly once. A fallback
	// must not silently switch snapshots if the chain advances between calls.
	base, at, err := verifyERC20AuthorityBase(ctx, rpc, chainID, contract, signer, confirmations)
	if err != nil {
		return AuthorityEvidence{}, err
	}
	owner, ownerErr := verifyOwnerAt(ctx, rpc, contract, signer, at)
	if ownerErr == nil {
		base.Owner = owner
		base.Mechanism = "owner()"
		base.VerifiedAt = time.Now().UTC()
		if err := ctx.Err(); err != nil {
			return AuthorityEvidence{}, err
		}
		return base, nil
	}
	if err := ctx.Err(); err != nil {
		return AuthorityEvidence{}, err
	}
	if operatorRole == (common.Hash{}) {
		return AuthorityEvidence{}, ownerErr
	}
	if err := verifyRoleAt(ctx, rpc, contract, signer, at, operatorRole); err != nil {
		return AuthorityEvidence{}, fmt.Errorf("owner authority: %v; configured role authority: %w", ownerErr, err)
	}
	base.Owner = signer
	base.Mechanism = "access_control:" + operatorRole.Hex()
	base.VerifiedAt = time.Now().UTC()
	if err := ctx.Err(); err != nil {
		return AuthorityEvidence{}, err
	}
	return base, nil
}

// VerifyERC20Owner returns evidence only for a positive, unambiguous owner()
// match on a non-proxy contract at a confirmation-delayed block. Errors mean
// manual review, not permission to auto-approve.
func VerifyERC20Owner(ctx context.Context, rpc AuthorityReader, chainID int64, contract, signer common.Address, confirmations uint64) (AuthorityEvidence, error) {
	if ctx == nil {
		return AuthorityEvidence{}, errors.New("authority verification requires context")
	}
	if err := ctx.Err(); err != nil {
		return AuthorityEvidence{}, err
	}
	if nilSenderDependency499(rpc) || chainID <= 0 || confirmations == 0 || contract == (common.Address{}) || signer == (common.Address{}) {
		return AuthorityEvidence{}, errors.New("invalid authority verification inputs")
	}
	base, at, err := verifyERC20AuthorityBase(ctx, rpc, chainID, contract, signer, confirmations)
	if err != nil {
		return AuthorityEvidence{}, err
	}
	owner, err := verifyOwnerAt(ctx, rpc, contract, signer, at)
	if err != nil {
		return AuthorityEvidence{}, err
	}
	base.Owner = owner
	base.Mechanism = "owner()"
	base.VerifiedAt = time.Now().UTC()
	if err := ctx.Err(); err != nil {
		return AuthorityEvidence{}, err
	}
	return base, nil
}

func verifyOwnerAt(ctx context.Context, rpc AuthorityReader, contract, signer common.Address, at *big.Int) (common.Address, error) {
	if err := ctx.Err(); err != nil {
		return common.Address{}, err
	}
	selector := crypto.Keccak256([]byte("owner()"))[:4]
	output, err := rpc.CallContract(ctx, ethereum.CallMsg{To: &contract, Data: selector}, at)
	if err != nil {
		return common.Address{}, fmt.Errorf("owner call: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return common.Address{}, err
	}
	if len(output) != 32 {
		return common.Address{}, errors.New("invalid owner ABI response")
	}
	for _, b := range output[:12] {
		if b != 0 {
			return common.Address{}, errors.New("noncanonical owner ABI response")
		}
	}
	owner := common.BytesToAddress(output[12:])
	if owner == (common.Address{}) || owner != signer {
		return common.Address{}, errors.New("signer is not verified contract owner")
	}
	if err := ctx.Err(); err != nil {
		return common.Address{}, err
	}
	return owner, nil
}

// verifyERC20AuthorityBase performs the shared network, code, proxy and
// canonical metadata checks at a single confirmation-delayed block.
func verifyERC20AuthorityBase(ctx context.Context, rpc AuthorityReader, chainID int64, contract, signer common.Address, confirmations uint64) (AuthorityEvidence, *big.Int, error) {
	if ctx == nil {
		return AuthorityEvidence{}, nil, errors.New("authority verification requires context")
	}
	if err := ctx.Err(); err != nil {
		return AuthorityEvidence{}, nil, err
	}
	if nilSenderDependency499(rpc) || chainID <= 0 || confirmations == 0 || contract == (common.Address{}) || signer == (common.Address{}) {
		return AuthorityEvidence{}, nil, errors.New("invalid authority verification inputs")
	}
	actual, err := rpc.ChainID(ctx)
	if err != nil {
		return AuthorityEvidence{}, nil, fmt.Errorf("chain id: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return AuthorityEvidence{}, nil, err
	}
	if actual == nil || !actual.IsInt64() || actual.Int64() != chainID {
		return AuthorityEvidence{}, nil, errors.New("authority RPC chain mismatch")
	}
	latest, err := rpc.BlockNumber(ctx)
	if err != nil {
		return AuthorityEvidence{}, nil, fmt.Errorf("block number: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return AuthorityEvidence{}, nil, err
	}
	if latest < confirmations {
		return AuthorityEvidence{}, nil, errors.New("insufficient confirmed blocks")
	}
	block := latest - confirmations
	at := new(big.Int).SetUint64(block)
	code, err := rpc.CodeAt(ctx, contract, at)
	if err != nil {
		return AuthorityEvidence{}, nil, fmt.Errorf("contract code: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return AuthorityEvidence{}, nil, err
	}
	if len(code) == 0 {
		return AuthorityEvidence{}, nil, errors.New("no contract bytecode")
	}
	// Standard EIP-1967 implementation, beacon and admin slots. A populated slot means
	// that the contract requires a separate, explicitly reviewed proxy policy.
	for _, slot := range []string{"eip1967.proxy.implementation", "eip1967.proxy.beacon", "eip1967.proxy.admin"} {
		hash := crypto.Keccak256Hash([]byte(slot))
		key := new(big.Int).Sub(hash.Big(), big.NewInt(1))
		raw, e := rpc.StorageAt(ctx, contract, common.BigToHash(key), at)
		if e != nil {
			return AuthorityEvidence{}, nil, fmt.Errorf("proxy inspection: %w", e)
		}
		// eth_getStorageAt must return exactly one 32-byte EVM storage word.
		// An empty, truncated or oversized RPC response is not evidence of an
		// empty proxy slot; treating it as zero would silently bypass this guard.
		if err := ctx.Err(); err != nil {
			return AuthorityEvidence{}, nil, err
		}
		if len(raw) != 32 {
			return AuthorityEvidence{}, nil, errors.New("invalid proxy storage ABI response")
		}
		if new(big.Int).SetBytes(raw).Sign() != 0 {
			return AuthorityEvidence{}, nil, errors.New("proxy authority requires manual review")
		}
	}
	// EIP-1167 minimal proxies delegate execution to another contract.
	if len(code) >= 45 {
		prefix := common.FromHex("0x363d3d373d3d3d363d73")
		for i := 0; i+45 <= len(code); i++ {
			if string(code[i:i+len(prefix)]) == string(prefix) {
				return AuthorityEvidence{}, nil, errors.New("minimal proxy requires manual review")
			}
		}
	}
	// A successful owner() call is not sufficient to prove this is an ERC20.
	// Require canonical, bounded ERC20 metadata at the same confirmed block.
	name, err := readERC20String(ctx, rpc, contract, at, "name()")
	if err != nil {
		return AuthorityEvidence{}, nil, fmt.Errorf("token name: %w", err)
	}
	symbol, err := readERC20String(ctx, rpc, contract, at, "symbol()")
	if err != nil {
		return AuthorityEvidence{}, nil, fmt.Errorf("token symbol: %w", err)
	}
	decimals, err := readERC20Decimals(ctx, rpc, contract, at)
	if err != nil {
		return AuthorityEvidence{}, nil, fmt.Errorf("token decimals: %w", err)
	}
	// ERC20 metadata alone is not evidence that a contract implements ERC20.
	// Require the standard read-only supply and balance methods to return a
	// canonical uint256 at the same confirmed block. This is a conservative
	// interface check, not a proof of transfer semantics.
	for _, call := range []struct {
		method string
		data   []byte
	}{
		{"totalSupply()", crypto.Keccak256([]byte("totalSupply()"))[:4]},
		{"balanceOf(address)", append(append([]byte(nil), crypto.Keccak256([]byte("balanceOf(address)"))[:4]...), common.LeftPadBytes(signer.Bytes(), 32)...)},
	} {
		if err := ctx.Err(); err != nil {
			return AuthorityEvidence{}, nil, err
		}
		output, callErr := rpc.CallContract(ctx, ethereum.CallMsg{To: &contract, Data: call.data}, at)
		if callErr != nil {
			return AuthorityEvidence{}, nil, fmt.Errorf("ERC20 %s: %w", call.method, callErr)
		}
		if err := ctx.Err(); err != nil {
			return AuthorityEvidence{}, nil, err
		}
		if len(output) != 32 {
			return AuthorityEvidence{}, nil, fmt.Errorf("ERC20 %s: invalid uint256 ABI response", call.method)
		}
	}
	if err := ctx.Err(); err != nil {
		return AuthorityEvidence{}, nil, err
	}
	return AuthorityEvidence{ChainID: chainID, Block: block, Contract: contract, Signer: signer, Name: name, Symbol: symbol, Decimals: decimals}, at, nil
}

// VerifyERC20Role verifies an operator-allowlisted, non-default AccessControl
// role. The role MUST come from trusted operator configuration, never a Wallet
// request. This primitive does not enable automatic registration by itself.
func VerifyERC20Role(ctx context.Context, rpc AuthorityReader, chainID int64, contract, signer common.Address, confirmations uint64, role common.Hash) (AuthorityEvidence, error) {
	if role == (common.Hash{}) {
		return AuthorityEvidence{}, errors.New("default admin role cannot authorize token registration")
	}
	base, at, err := verifyERC20AuthorityBase(ctx, rpc, chainID, contract, signer, confirmations)
	if err != nil {
		return AuthorityEvidence{}, err
	}
	if err := verifyRoleAt(ctx, rpc, contract, signer, at, role); err != nil {
		return AuthorityEvidence{}, err
	}
	base.Owner = signer
	base.Mechanism = "access_control:" + role.Hex()
	base.VerifiedAt = time.Now().UTC()
	if err := ctx.Err(); err != nil {
		return AuthorityEvidence{}, err
	}
	return base, nil
}

func verifyRoleAt(ctx context.Context, rpc AuthorityReader, contract, signer common.Address, at *big.Int, role common.Hash) error {
	if role == (common.Hash{}) {
		return errors.New("default admin role cannot authorize token registration")
	}
	// ERC-165 requires positive support for ERC-165 itself and a negative
	// answer for the reserved invalid interface ID. Checking only the
	// AccessControl ID would accept contracts that blindly return true.
	for _, check := range []struct {
		id   [4]byte
		want bool
	}{
		{[4]byte{0x01, 0xff, 0xc9, 0xa7}, true},
		{[4]byte{0xff, 0xff, 0xff, 0xff}, false},
		{[4]byte{0x79, 0x65, 0xdb, 0x0b}, true},
	} {
		if err := ctx.Err(); err != nil {
			return err
		}
		supports := make([]byte, 4+32)
		copy(supports[:4], crypto.Keccak256([]byte("supportsInterface(bytes4)"))[:4])
		copy(supports[4:8], check.id[:])
		response, callErr := rpc.CallContract(ctx, ethereum.CallMsg{To: &contract, Data: supports}, at)
		if callErr != nil {
			return fmt.Errorf("ERC165 interface check: %w", callErr)
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if !canonicalBool(response, check.want) {
			return errors.New("ERC165/AccessControl interface not positively verified")
		}
	}
	data := make([]byte, 4+32+32)
	copy(data, crypto.Keccak256([]byte("hasRole(bytes32,address)"))[:4])
	copy(data[4:36], role[:])
	copy(data[4+32+12:], signer.Bytes())
	if err := ctx.Err(); err != nil {
		return err
	}
	response, err := rpc.CallContract(ctx, ethereum.CallMsg{To: &contract, Data: data}, at)
	if err != nil {
		return fmt.Errorf("hasRole: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if !canonicalTrue(response) {
		return errors.New("signer lacks allowlisted AccessControl role")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return nil
}

func canonicalTrue(response []byte) bool { return canonicalBool(response, true) }

func canonicalBool(response []byte, want bool) bool {
	expected := byte(0)
	if want {
		expected = 1
	}
	if len(response) != 32 || response[31] != expected {
		return false
	}
	for _, b := range response[:31] {
		if b != 0 {
			return false
		}
	}
	return true
}

// readERC20String accepts canonical ABI dynamic strings only; legacy bytes32
// metadata is intentionally routed to manual review rather than guessed.
func readERC20String(ctx context.Context, rpc AuthorityReader, contract common.Address, at *big.Int, method string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	selector := crypto.Keccak256([]byte(method))[:4]
	out, err := rpc.CallContract(ctx, ethereum.CallMsg{To: &contract, Data: selector}, at)
	if err != nil {
		return "", err
	}
	if err := ctx.Err(); err != nil {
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
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	selector := crypto.Keccak256([]byte("decimals()"))[:4]
	out, err := rpc.CallContract(ctx, ethereum.CallMsg{To: &contract, Data: selector}, at)
	if err != nil {
		return 0, err
	}
	if err := ctx.Err(); err != nil {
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
