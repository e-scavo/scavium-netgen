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
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

// AuthorityReader is backed by an operator-selected, chain-ID-validated RPC client.
// Never construct it from an endpoint supplied by a registration requester.
type AuthorityReader interface {
	ChainID(context.Context) (*big.Int, error)
	BlockNumber(context.Context) (uint64, error)
	HeaderByNumber(context.Context, *big.Int) (*types.Header, error)
	CodeAt(context.Context, common.Address, *big.Int) ([]byte, error)
	StorageAt(context.Context, common.Address, common.Hash, *big.Int) ([]byte, error)
	CallContract(context.Context, ethereum.CallMsg, *big.Int) ([]byte, error)
}

type AuthorityEvidence struct {
	ChainID              int64
	Block                uint64
	Contract             common.Address
	Signer               common.Address
	Owner                common.Address
	Mechanism            string
	Name                 string
	Symbol               string
	Decimals             uint8
	BlockHash            common.Hash
	VerifiedAt           time.Time
	codeHash             common.Hash    // pinned runtime code; never exported as authority evidence
	supplyWord           common.Hash    // initial totalSupply() ABI word at the pinned block
	balanceWord          common.Hash    // initial balanceOf(signer) ABI word at the pinned block
	fallbackOwner        common.Address // actual non-signer owner on initial role fallback
	fallbackOwnerChecked bool           // only combined policy makes an initial owner decision
}

// authorityDenial6572 distinguishes a verified negative authority/policy
// result from missing, malformed or inconsistent RPC evidence. Preserve the
// historical error strings and owner-mismatch fallback sentinel.
type authorityDenial6572 string

func (e authorityDenial6572) Error() string { return string(e) }
func AuthorityDenied6572(err error) bool {
	var denial authorityDenial6572
	return errors.Is(err, errAuthorityOwnerMismatch) || errors.As(err, &denial)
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
		if err := recheckAuthorityNetwork(ctx, rpc, chainID, base.Block, confirmations, base.BlockHash); err != nil {
			return AuthorityEvidence{}, err
		}
		if err := recheckAuthorityCode(ctx, rpc, base, at); err != nil {
			return AuthorityEvidence{}, err
		}
		if err := recheckAuthorityProxyStorage(ctx, rpc, base.Contract, at); err != nil {
			return AuthorityEvidence{}, err
		}
		if err := recheckAuthorityMetadata(ctx, rpc, base, at); err != nil {
			return AuthorityEvidence{}, err
		}
		if err := recheckAuthorityERC20Interface(ctx, rpc, base, at); err != nil {
			return AuthorityEvidence{}, err
		}
		if err := recheckAuthorityGrant(ctx, rpc, base, at, operatorRole); err != nil {
			return AuthorityEvidence{}, err
		}
		// Iter1101: the final owner/role and metadata RPC calls can themselves
		// straddle a same-height reorg. Recheck the pinned canonical block
		// after ALL reads, not only before consistency checks.
		if err := recheckAuthorityNetwork(ctx, rpc, chainID, base.Block, confirmations, base.BlockHash); err != nil {
			return AuthorityEvidence{}, err
		}
		base.VerifiedAt = time.Now().UTC()
		return base, nil
	}
	if err := ctx.Err(); err != nil {
		return AuthorityEvidence{}, err
	}
	// Iter1113: role fallback is authorized ONLY by a positively decoded
	// non-owner decision, never by an unclassified owner verification error.
	if operatorRole == (common.Hash{}) || !errors.Is(ownerErr, errAuthorityOwnerMismatch) {
		return AuthorityEvidence{}, ownerErr
	}
	base.fallbackOwner = owner
	base.fallbackOwnerChecked = true
	if err := verifyRoleAt(ctx, rpc, contract, signer, at, operatorRole); err != nil {
		return AuthorityEvidence{}, fmt.Errorf("owner authority: %v; configured role authority: %w", ownerErr, err)
	}
	base.Owner = signer
	base.Mechanism = "access_control:" + operatorRole.Hex()
	if err := recheckAuthorityNetwork(ctx, rpc, chainID, base.Block, confirmations, base.BlockHash); err != nil {
		return AuthorityEvidence{}, err
	}
	if err := recheckAuthorityCode(ctx, rpc, base, at); err != nil {
		return AuthorityEvidence{}, err
	}
	if err := recheckAuthorityProxyStorage(ctx, rpc, base.Contract, at); err != nil {
		return AuthorityEvidence{}, err
	}
	if err := recheckAuthorityMetadata(ctx, rpc, base, at); err != nil {
		return AuthorityEvidence{}, err
	}
	if err := recheckAuthorityERC20Interface(ctx, rpc, base, at); err != nil {
		return AuthorityEvidence{}, err
	}
	if err := recheckAuthorityGrant(ctx, rpc, base, at, operatorRole); err != nil {
		return AuthorityEvidence{}, err
	}
	// Iter1101: the final owner/role and metadata RPC calls can themselves
	// straddle a same-height reorg. Recheck the pinned canonical block
	// after ALL reads, not only before consistency checks.
	if err := recheckAuthorityNetwork(ctx, rpc, chainID, base.Block, confirmations, base.BlockHash); err != nil {
		return AuthorityEvidence{}, err
	}
	base.VerifiedAt = time.Now().UTC()
	return base, nil
}

// RecheckAuthorityCanonicalBeforeCommit4963 verifies that the chain identity,
// confirmation depth and canonical block hash still match a verified grant at
// the persistence boundary. VerifyERC20Authority already performs this check
// before returning, but a database lock or slow audit can outlive that RPC
// snapshot. Callers must fail closed if this check fails; it cannot guarantee
// that the chain will never reorganize after the database commit.
func RecheckAuthorityCanonicalBeforeCommit4963(ctx context.Context, rpc AuthorityReader, evidence AuthorityEvidence, confirmations uint64) error {
	if evidence.ChainID <= 0 || evidence.Block == 0 || evidence.BlockHash == (common.Hash{}) || confirmations == 0 {
		return errors.New("incomplete authority evidence for persistence")
	}
	return recheckAuthorityNetwork(ctx, rpc, evidence.ChainID, evidence.Block, confirmations, evidence.BlockHash)
}

// recheckAuthorityNetwork rejects RPC endpoint drift and head regression after
// authority calls. A numeric block tag alone does not pin a chain snapshot.
// The pinned header hash is rechecked after authority calls. This is a
// point-in-time consistency guard, not a substitute for live-chain acceptance.
func recheckAuthorityNetwork(ctx context.Context, rpc AuthorityReader, chainID int64, block, confirmations uint64, expected common.Hash) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	actual, err := rpc.ChainID(ctx)
	if err != nil {
		return fmt.Errorf("authority final chain id: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if actual == nil || !actual.IsInt64() || actual.Int64() != chainID {
		return errors.New("authority RPC chain changed during verification")
	}
	head, err := rpc.BlockNumber(ctx)
	if err != nil {
		return fmt.Errorf("authority final block number: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if head < block || head-block < confirmations {
		return errors.New("authority confirmation depth regressed during verification")
	}
	hash, err := authorityBlockHash(ctx, rpc, block)
	if err != nil {
		return fmt.Errorf("authority final canonical block: %w", err)
	}
	if hash != expected {
		return errors.New("authority canonical block changed during verification")
	}
	// Iter1117: an RPC implementation may ignore cancellation. Never return
	// positive authority after the final canonical-header read is cancelled.
	return ctx.Err()
}

// recheckAuthorityCode rejects inconsistent RPC responses at the pinned block.
// A stable header hash does not by itself prove that a load-balanced or faulty
// endpoint returned consistent code for all calls in a verification.
func recheckAuthorityCode(ctx context.Context, rpc AuthorityReader, evidence AuthorityEvidence, at *big.Int) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	code, err := rpc.CodeAt(ctx, evidence.Contract, at)
	if err != nil {
		return fmt.Errorf("authority final contract code: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if len(code) == 0 || crypto.Keccak256Hash(code) != evidence.codeHash {
		return errors.New("authority contract code changed during verification")
	}
	return nil
}

// recheckAuthorityProxyStorage ensures an RPC endpoint cannot return empty proxy
// slots during discovery and populated slots after authority has been proven.
// Both reads use the same confirmed block; inconsistent responses fail closed.
func recheckAuthorityProxyStorage(ctx context.Context, rpc AuthorityReader, contract common.Address, at *big.Int) error {
	slots := []common.Hash{}
	for _, name := range []string{"eip1967.proxy.implementation", "eip1967.proxy.beacon", "eip1967.proxy.admin", "eip1967.proxy.rollback"} {
		key := new(big.Int).Sub(crypto.Keccak256Hash([]byte(name)).Big(), big.NewInt(1))
		slots = append(slots, common.BigToHash(key))
	}
	slots = append(slots, crypto.Keccak256Hash([]byte("PROXIABLE")))
	for _, slot := range slots {
		if err := ctx.Err(); err != nil {
			return err
		}
		word, err := rpc.StorageAt(ctx, contract, slot, at)
		if err != nil {
			return fmt.Errorf("authority final proxy inspection: %w", err)
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if len(word) != 32 || new(big.Int).SetBytes(word).Sign() != 0 {
			return errors.New("authority proxy storage changed or is malformed during verification")
		}
	}
	return nil
}

// recheckAuthorityMetadata rejects inconsistent RPC metadata returned for the
// same confirmed block. This complements the pinned code, storage and grant
// checks: a stable code hash does not imply a consistent RPC call response.
func recheckAuthorityMetadata(ctx context.Context, rpc AuthorityReader, ev AuthorityEvidence, at *big.Int) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	name, err := readERC20String(ctx, rpc, ev.Contract, at, "name()")
	if err != nil {
		return fmt.Errorf("authority final token name: %w", err)
	}
	if name != ev.Name {
		return errors.New("authority token name changed during verification")
	}
	symbol, err := readERC20String(ctx, rpc, ev.Contract, at, "symbol()")
	if err != nil {
		return fmt.Errorf("authority final token symbol: %w", err)
	}
	if symbol != ev.Symbol {
		return errors.New("authority token symbol changed during verification")
	}
	decimals, err := readERC20Decimals(ctx, rpc, ev.Contract, at)
	if err != nil {
		return fmt.Errorf("authority final token decimals: %w", err)
	}
	if decimals != ev.Decimals {
		return errors.New("authority token decimals changed during verification")
	}
	return ctx.Err()
}

// recheckAuthorityERC20Interface prevents inconsistent RPC backends from
// returning a plausible ERC20 interface during discovery and a malformed one
// later at the same confirmed block. It does not prove transfer semantics.
func recheckAuthorityERC20Interface(ctx context.Context, rpc AuthorityReader, ev AuthorityEvidence, at *big.Int) error {
	for _, method := range []struct {
		name string
		data []byte
		want common.Hash
	}{
		{"totalSupply()", crypto.Keccak256([]byte("totalSupply()"))[:4], ev.supplyWord},
		{"balanceOf(address)", append(append([]byte(nil), crypto.Keccak256([]byte("balanceOf(address)"))[:4]...), common.LeftPadBytes(ev.Signer.Bytes(), 32)...), ev.balanceWord},
	} {
		if err := ctx.Err(); err != nil {
			return err
		}
		output, err := rpc.CallContract(ctx, ethereum.CallMsg{To: &ev.Contract, Data: method.data}, at)
		if err != nil {
			return fmt.Errorf("authority final ERC20 %s: %w", method.name, err)
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if len(output) != 32 {
			return fmt.Errorf("authority final ERC20 %s: invalid uint256 ABI response", method.name)
		}
		if common.BytesToHash(output) != method.want {
			return fmt.Errorf("authority final ERC20 %s: value changed at pinned block", method.name)
		}
	}
	return ctx.Err()
}

// recheckAuthorityGrant requires the original positive owner/role evidence to
// remain consistent at the pinned block before it can be returned to a caller.
// This defends against inconsistent RPC backends, not future role revocation.
func recheckAuthorityGrant(ctx context.Context, rpc AuthorityReader, ev AuthorityEvidence, at *big.Int, role common.Hash) error {
	if ev.Mechanism == "owner()" {
		owner, err := verifyOwnerAt(ctx, rpc, ev.Contract, ev.Signer, at)
		if err != nil {
			return fmt.Errorf("authority final owner verification: %w", err)
		}
		if owner != ev.Owner {
			return errors.New("authority owner changed during verification")
		}
		return nil
	}
	if role == (common.Hash{}) || ev.Mechanism != "access_control:"+role.Hex() {
		return errors.New("authority final role mechanism mismatch")
	}
	// Iter1115: a role fallback also relies on the initial negative Ownable
	// decision. Recheck that decision at the pinned block before accepting
	// the role; an RPC that changes owner() to a match, malformed ABI, or
	// transport error must not yield positive combined authority evidence.
	if ev.fallbackOwnerChecked {
		currentOwner, ownerErr := verifyOwnerAt(ctx, rpc, ev.Contract, ev.Signer, at)
		if !errors.Is(ownerErr, errAuthorityOwnerMismatch) {
			if ownerErr == nil {
				return errors.New("authority owner decision changed during role fallback")
			}
			return fmt.Errorf("authority final fallback owner verification: %w", ownerErr)
		} else if currentOwner != ev.fallbackOwner {
			return errors.New("authority fallback owner identity changed at pinned block")
		}
	}
	if err := verifyRoleAt(ctx, rpc, ev.Contract, ev.Signer, at, role); err != nil {
		return fmt.Errorf("authority final role verification: %w", err)
	}
	return nil
}

// authorityBlockHash pins the confirmed block identity, not merely its height.
// An absent/malformed header cannot establish positive authority.
func authorityBlockHash(ctx context.Context, rpc AuthorityReader, block uint64) (common.Hash, error) {
	if err := ctx.Err(); err != nil {
		return common.Hash{}, err
	}
	header, err := rpc.HeaderByNumber(ctx, new(big.Int).SetUint64(block))
	if err != nil {
		return common.Hash{}, err
	}
	if err := ctx.Err(); err != nil {
		return common.Hash{}, err
	}
	if header == nil || header.Number == nil || !header.Number.IsUint64() || header.Number.Uint64() != block {
		return common.Hash{}, errors.New("missing or inconsistent authority block header")
	}
	hash, err := PublishedCanonicalHeaderHash6488_18(ctx, rpc, header)
	if err != nil {
		return common.Hash{}, fmt.Errorf("published authority block identity: %w", err)
	}
	if hash == (common.Hash{}) {
		return common.Hash{}, errors.New("invalid authority block hash")
	}
	return hash, nil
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
	if err := recheckAuthorityNetwork(ctx, rpc, chainID, base.Block, confirmations, base.BlockHash); err != nil {
		return AuthorityEvidence{}, err
	}
	if err := recheckAuthorityCode(ctx, rpc, base, at); err != nil {
		return AuthorityEvidence{}, err
	}
	if err := recheckAuthorityProxyStorage(ctx, rpc, base.Contract, at); err != nil {
		return AuthorityEvidence{}, err
	}
	if err := recheckAuthorityMetadata(ctx, rpc, base, at); err != nil {
		return AuthorityEvidence{}, err
	}
	if err := recheckAuthorityERC20Interface(ctx, rpc, base, at); err != nil {
		return AuthorityEvidence{}, err
	}
	if err := recheckAuthorityGrant(ctx, rpc, base, at, common.Hash{}); err != nil {
		return AuthorityEvidence{}, err
	}
	// Iter1101: the final owner/role and metadata RPC calls can themselves
	// straddle a same-height reorg. Recheck the pinned canonical block
	// after ALL reads, not only before consistency checks.
	if err := recheckAuthorityNetwork(ctx, rpc, chainID, base.Block, confirmations, base.BlockHash); err != nil {
		return AuthorityEvidence{}, err
	}
	base.VerifiedAt = time.Now().UTC()
	return base, nil
}

// errAuthorityOwnerRPC distinguishes an unavailable owner() RPC from a
// negative or unsupported Ownable result. Only the latter permits a
// configured AccessControl fallback.
var errAuthorityOwnerRPC = errors.New("owner RPC unavailable")

// A malformed owner() ABI word is ambiguous evidence, not a negative
// ownership decision. Never grant authority through a role fallback.
var errAuthorityOwnerMalformed = errors.New("malformed owner ABI")

// errAuthorityOwnerMismatch is the sole negative decision that permits
// an explicitly configured AccessControl role fallback.
var errAuthorityOwnerMismatch = errors.New("signer is not verified contract owner")

func verifyOwnerAt(ctx context.Context, rpc AuthorityReader, contract, signer common.Address, at *big.Int) (common.Address, error) {
	if err := ctx.Err(); err != nil {
		return common.Address{}, err
	}
	selector := crypto.Keccak256([]byte("owner()"))[:4]
	output, err := rpc.CallContract(ctx, ethereum.CallMsg{To: &contract, Data: selector}, at)
	if err != nil {
		return common.Address{}, fmt.Errorf("%w: %w", errAuthorityOwnerRPC, err)
	}
	if err := ctx.Err(); err != nil {
		return common.Address{}, err
	}
	if len(output) != 32 {
		return common.Address{}, fmt.Errorf("%w: invalid response length", errAuthorityOwnerMalformed)
	}
	for _, b := range output[:12] {
		if b != 0 {
			return common.Address{}, fmt.Errorf("%w: noncanonical address padding", errAuthorityOwnerMalformed)
		}
	}
	owner := common.BytesToAddress(output[12:])
	if owner == (common.Address{}) || owner != signer {
		return owner, errAuthorityOwnerMismatch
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
	// A genesis-height snapshot cannot be used as activation evidence: the
	// durable activation boundary requires a nonzero canonical block number.
	// Reject it here for owner, role and combined verification alike, rather
	// than returning evidence that the SQLite activation layer must discard.
	if block == 0 {
		return AuthorityEvidence{}, nil, errors.New("authority requires a non-genesis confirmed block")
	}
	at := new(big.Int).SetUint64(block)
	blockHash, err := authorityBlockHash(ctx, rpc, block)
	if err != nil {
		return AuthorityEvidence{}, nil, fmt.Errorf("authority initial canonical block: %w", err)
	}
	code, err := rpc.CodeAt(ctx, contract, at)
	if err != nil {
		return AuthorityEvidence{}, nil, fmt.Errorf("contract code: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return AuthorityEvidence{}, nil, err
	}
	if len(code) == 0 {
		return AuthorityEvidence{}, nil, authorityDenial6572("no contract bytecode")
	}
	// EIP-170 bounds deployed runtime code to 24,576 bytes. An oversized
	// response is not safe evidence for automatic registration (including
	// historical or nonconforming chains); require operator review.
	if len(code) > 24576 {
		return AuthorityEvidence{}, nil, authorityDenial6572("oversized contract bytecode requires manual review")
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
			return AuthorityEvidence{}, nil, authorityDenial6572("proxy authority requires manual review")
		}
	}
	// ERC-1822/UUPS implementations may use the original PROXIABLE slot
	// (keccak256("PROXIABLE")), which is not an EIP-1967 slot. A populated
	// slot indicates delegation/upgradeability and requires manual review.
	// The EIP-1967 rollback slot is also inspected for legacy UUPS proxies.
	for _, slot := range []common.Hash{
		crypto.Keccak256Hash([]byte("PROXIABLE")),
		common.BigToHash(new(big.Int).Sub(crypto.Keccak256Hash([]byte("eip1967.proxy.rollback")).Big(), big.NewInt(1))),
	} {
		raw, e := rpc.StorageAt(ctx, contract, slot, at)
		if e != nil {
			return AuthorityEvidence{}, nil, fmt.Errorf("legacy proxy inspection: %w", e)
		}
		if err := ctx.Err(); err != nil {
			return AuthorityEvidence{}, nil, err
		}
		if len(raw) != 32 {
			return AuthorityEvidence{}, nil, errors.New("invalid legacy proxy storage ABI response")
		}
		if new(big.Int).SetBytes(raw).Sign() != 0 {
			return AuthorityEvidence{}, nil, authorityDenial6572("legacy proxy authority requires manual review")
		}
	}
	// EIP-7702 delegated accounts expose a 23-byte delegation designator,
	// not ordinary token bytecode. A wallet delegation cannot establish
	// token ownership through this conservative auto-approval policy.
	if len(code) >= 2 && code[0] == 0xef && code[1] == 0x01 {
		return AuthorityEvidence{}, nil, authorityDenial6572("delegated account code requires manual review")
	}
	// PUSH0-based minimal proxies are a distinct runtime encoding from the
	// classic EIP-1167 prefix. Neither may be auto-approved via owner/role.
	push0ProxyPrefix := common.FromHex("0x365f5f375f5f365f73")
	for i := 0; i+len(push0ProxyPrefix)+20 <= len(code); i++ {
		if string(code[i:i+len(push0ProxyPrefix)]) == string(push0ProxyPrefix) {
			return AuthorityEvidence{}, nil, authorityDenial6572("PUSH0 minimal proxy requires manual review")
		}
	}
	// EIP-1167 minimal proxies delegate execution to another contract.
	if len(code) >= 45 {
		prefix := common.FromHex("0x363d3d373d3d3d363d73")
		for i := 0; i+45 <= len(code); i++ {
			if string(code[i:i+len(prefix)]) == string(prefix) {
				return AuthorityEvidence{}, nil, authorityDenial6572("minimal proxy requires manual review")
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
	var supplyWord, balanceWord common.Hash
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
		if call.method == "totalSupply()" {
			supplyWord = common.BytesToHash(output)
		} else {
			balanceWord = common.BytesToHash(output)
		}
	}
	if err := ctx.Err(); err != nil {
		return AuthorityEvidence{}, nil, err
	}
	return AuthorityEvidence{ChainID: chainID, Block: block, BlockHash: blockHash, Contract: contract, Signer: signer, Name: name, Symbol: symbol, Decimals: decimals, codeHash: crypto.Keccak256Hash(code), supplyWord: supplyWord, balanceWord: balanceWord}, at, nil
}

// VerifyERC20Role verifies an operator-allowlisted, non-default AccessControl
// role. The role MUST come from trusted operator configuration, never a Wallet
// request. This primitive does not enable automatic registration by itself.
func VerifyERC20Role(ctx context.Context, rpc AuthorityReader, chainID int64, contract, signer common.Address, confirmations uint64, role common.Hash) (AuthorityEvidence, error) {
	if role == (common.Hash{}) {
		return AuthorityEvidence{}, authorityDenial6572("default admin role cannot authorize token registration")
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
	if err := recheckAuthorityNetwork(ctx, rpc, chainID, base.Block, confirmations, base.BlockHash); err != nil {
		return AuthorityEvidence{}, err
	}
	if err := recheckAuthorityCode(ctx, rpc, base, at); err != nil {
		return AuthorityEvidence{}, err
	}
	if err := recheckAuthorityProxyStorage(ctx, rpc, base.Contract, at); err != nil {
		return AuthorityEvidence{}, err
	}
	if err := recheckAuthorityMetadata(ctx, rpc, base, at); err != nil {
		return AuthorityEvidence{}, err
	}
	if err := recheckAuthorityERC20Interface(ctx, rpc, base, at); err != nil {
		return AuthorityEvidence{}, err
	}
	if err := recheckAuthorityGrant(ctx, rpc, base, at, role); err != nil {
		return AuthorityEvidence{}, err
	}
	// Iter1101: the final owner/role and metadata RPC calls can themselves
	// straddle a same-height reorg. Recheck the pinned canonical block
	// after ALL reads, not only before consistency checks.
	if err := recheckAuthorityNetwork(ctx, rpc, chainID, base.Block, confirmations, base.BlockHash); err != nil {
		return AuthorityEvidence{}, err
	}
	base.VerifiedAt = time.Now().UTC()
	return base, nil
}

func verifyRoleAt(ctx context.Context, rpc AuthorityReader, contract, signer common.Address, at *big.Int, role common.Hash) error {
	if role == (common.Hash{}) {
		return authorityDenial6572("default admin role cannot authorize token registration")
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
			if canonicalBool(response, !check.want) {
				return authorityDenial6572("ERC165/AccessControl interface not positively verified")
			}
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
		if canonicalBool(response, false) {
			return authorityDenial6572("signer lacks allowlisted AccessControl role")
		}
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
		return 0, authorityDenial6572("unsupported token decimals")
	}
	return out[31], nil
}
