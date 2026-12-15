// Package chain provides blockchain client abstractions and implementations.
// All interactions with go-ethereum are isolated here behind testable interfaces.
package chain

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"reflect"
	"strings"

	"scavium-netgen/cmd/scavium-faucet/internal/observability"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
)

// ChainClient abstracts the subset of the Ethereum JSON-RPC API used by this package.
// Implementations must be safe for concurrent use.
type ChainClient interface {
	// ChainID returns the chain ID of the connected network.
	ChainID(ctx context.Context) (*big.Int, error)
	// BalanceAt returns the wei balance of addr at the given block (nil = latest).
	BalanceAt(ctx context.Context, addr common.Address, blockNumber *big.Int) (*big.Int, error)
	// NonceAt returns the account nonce for addr at blockNumber.
	NonceAt(ctx context.Context, addr common.Address, blockNumber *big.Int) (uint64, error)
	// SuggestGasPrice returns the recommended legacy gas price.
	SuggestGasPrice(ctx context.Context) (*big.Int, error)
	// SendTransaction broadcasts a signed transaction to the network.
	SendTransaction(ctx context.Context, tx *types.Transaction) error
	// TransactionReceipt fetches the receipt for txHash (returns error if not yet mined).
	TransactionReceipt(ctx context.Context, txHash common.Hash) (*types.Receipt, error)
	// BlockNumber returns the number of the most recently mined block.
	BlockNumber(ctx context.Context) (uint64, error)
}

// CanonicalHeaderClient exposes block headers for canonical-chain verification.
// Production RPC clients implement this optional capability.
type CanonicalHeaderClient interface {
	HeaderByNumber(ctx context.Context, number *big.Int) (*types.Header, error)
}

// ClosableChainClient is a chain client with an owned connection lifecycle.
type ClosableChainClient interface {
	ChainClient
	Close()
}

// PendingNonceClient abstracts pending nonce visibility for operator runtime views.
type PendingNonceClient interface {
	PendingNonceAt(ctx context.Context, addr common.Address) (uint64, error)
}

// ContractCaller abstracts read-only eth_call access for optional ERC20 balance visibility.
type ContractCaller interface {
	CallContract(ctx context.Context, msg ethereum.CallMsg, blockNumber *big.Int) ([]byte, error)
}

// Client wraps ethclient.Client and implements ChainClient.
type Client struct {
	ec *ethclient.Client
}

var _ ChainClient = (*Client)(nil)
var _ PendingNonceClient = (*Client)(nil)
var _ ContractCaller = (*Client)(nil)
var _ AuthorityReader = (*Client)(nil)
var _ CanonicalRPCBlockReader6488_18 = (*Client)(nil)

// NewClient dials an Ethereum JSON-RPC endpoint and returns a ready-to-use Client.
func NewClient(ctx context.Context, rpcURL string) (*Client, error) {
	return dialClient2407(ctx, rpcURL, ethclient.DialContext)
}

// dialClient2407 owns the connection until cancellation has been checked after
// dialing. Some transports may finish a dial despite a concurrent cancellation;
// the caller must never receive that live handle on an abandoned startup.
func dialClient2407(ctx context.Context, rpcURL string, dial func(context.Context, string) (*ethclient.Client, error)) (*Client, error) {
	if ctx == nil {
		return nil, errors.New("RPC dial requires context")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if dial == nil {
		return nil, errors.New("RPC dial requires dialer")
	}
	ec, err := dial(ctx, rpcURL)
	if ctxErr := ctx.Err(); ctxErr != nil {
		if ec != nil {
			ec.Close()
		}
		return nil, ctxErr
	}
	if err != nil {
		if ec != nil {
			ec.Close()
		}
		return nil, fmt.Errorf("dial %s: %w", rpcURL, err)
	}
	if ec == nil {
		return nil, fmt.Errorf("dial %s: returned nil client", rpcURL)
	}
	return &Client{ec: ec}, nil
}

// RPCSelection describes the validated RPC endpoint selected at startup.
type RPCSelection struct {
	Client ClosableChainClient
	URL    string
	Index  int
}

type ClientFactory func(context.Context, string) (ClosableChainClient, error)

// NewValidatedClient dials the primary RPC URL and, only if necessary, tries
// configured secondaries in order. Every candidate is chain-ID validated before
// being returned. There is no load balancing and no per-transaction endpoint
// rotation, so transaction semantics remain identical after startup selection.
func NewValidatedClient(ctx context.Context, primaryURL string, secondaryURLs []string, expectedChainID int64) (RPCSelection, error) {
	return newValidatedClient(ctx, primaryURL, secondaryURLs, expectedChainID, func(ctx context.Context, rpcURL string) (ClosableChainClient, error) { return NewClient(ctx, rpcURL) })
}

func newValidatedClient(ctx context.Context, primaryURL string, secondaryURLs []string, expectedChainID int64, factory ClientFactory) (RPCSelection, error) {
	// Iter559: validate the entire selection boundary before dialing. A nil
	// factory or context must never panic or initiate a network connection.
	if ctx == nil {
		return RPCSelection{}, errors.New("RPC selection requires context")
	}
	if err := ctx.Err(); err != nil {
		return RPCSelection{}, err
	}
	if expectedChainID <= 0 {
		return RPCSelection{}, errors.New("RPC selection requires positive chain ID")
	}
	if factory == nil {
		return RPCSelection{}, errors.New("RPC selection requires client factory")
	}
	urls := CandidateRPCURLs(primaryURL, secondaryURLs)
	if len(urls) == 0 {
		return RPCSelection{}, errors.New("at least one RPC URL is required")
	}
	var errs []error
	for i, rpcURL := range urls {
		// Iter560: a cancelled selection must not silently fail over to another
		// provider. This is particularly important after a dial returns late.
		if err := ctx.Err(); err != nil {
			return RPCSelection{}, err
		}
		client, err := factory(ctx, rpcURL)
		// A factory may return a usable client alongside an error. Always
		// close that connection before trying a secondary endpoint.
		if err != nil {
			if !nilSenderDependency499(client) {
				client.Close()
			}
			if ctxErr := ctx.Err(); ctxErr != nil {
				return RPCSelection{}, ctxErr
			}
			errs = append(errs, fmt.Errorf("candidate %d %q: %w", i, rpcURL, err))
			continue
		}
		// Iter561: a typed-nil interface is not a valid RPC client. Never
		// dereference it through ValidateChainID or Close.
		if nilSenderDependency499(client) {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return RPCSelection{}, ctxErr
			}
			errs = append(errs, fmt.Errorf("candidate %d %q: factory returned nil client", i, rpcURL))
			continue
		}
		if ctxErr := ctx.Err(); ctxErr != nil {
			client.Close()
			return RPCSelection{}, ctxErr
		}
		if err := ValidateChainID(ctx, client, expectedChainID); err != nil {
			client.Close()
			if ctxErr := ctx.Err(); ctxErr != nil {
				return RPCSelection{}, ctxErr
			}
			errs = append(errs, fmt.Errorf("candidate %d %q: %w", i, rpcURL, err))
			continue
		}
		// Iter2405: validation is not the transfer-of-ownership boundary. A
		// cancellation observed after the chain-ID check must still close the
		// selected connection, not hand a cancelled startup a live RPC handle.
		if ctxErr := ctx.Err(); ctxErr != nil {
			client.Close()
			return RPCSelection{}, ctxErr
		}
		return RPCSelection{Client: client, URL: rpcURL, Index: i}, nil
	}
	return RPCSelection{}, errors.Join(errs...)
}

// CandidateRPCURLs returns the primary URL followed by de-duplicated secondary
// URLs. Empty entries are ignored to keep env parsing forgiving.
func CandidateRPCURLs(primaryURL string, secondaryURLs []string) []string {
	seen := map[string]struct{}{}
	out := make([]string, 0, 1+len(secondaryURLs))
	add := func(raw string) {
		u := strings.TrimSpace(raw)
		if u == "" {
			return
		}
		if _, exists := seen[u]; exists {
			return
		}
		seen[u] = struct{}{}
		out = append(out, u)
	}
	add(primaryURL)
	for _, u := range secondaryURLs {
		add(u)
	}
	return out
}

// Close releases the underlying connection.
func (c *Client) Close() { c.ec.Close() }

// TransactionByHash is available to read-only funding verification; it never broadcasts.
func (c *Client) TransactionByHash(ctx context.Context, h common.Hash) (*types.Transaction, bool, error) {
	defer observability.ObserveLifecycleRPC6572(ctx)()
	return c.ec.TransactionByHash(ctx, h)
}

func (c *Client) ChainID(ctx context.Context) (*big.Int, error) {
	defer observability.ObserveLifecycleRPC6572(ctx)()
	return c.ec.ChainID(ctx)
}

func (c *Client) BalanceAt(ctx context.Context, addr common.Address, blockNumber *big.Int) (*big.Int, error) {
	defer observability.ObserveLifecycleRPC6572(ctx)()
	return c.ec.BalanceAt(ctx, addr, blockNumber)
}

func (c *Client) NonceAt(ctx context.Context, addr common.Address, blockNumber *big.Int) (uint64, error) {
	return c.ec.NonceAt(ctx, addr, blockNumber)
}

func (c *Client) PendingNonceAt(ctx context.Context, addr common.Address) (uint64, error) {
	return c.ec.PendingNonceAt(ctx, addr)
}

func (c *Client) SuggestGasPrice(ctx context.Context) (*big.Int, error) {
	defer observability.ObserveLifecycleRPC6572(ctx)()
	return c.ec.SuggestGasPrice(ctx)
}

func (c *Client) SendTransaction(ctx context.Context, tx *types.Transaction) error {
	// Iter2981: ethclient.SendTransaction discards the JSON-RPC result. A node
	// may return a different hash (or null) without a transport error. Never
	// report that response as a successful broadcast: the caller must retain
	// its durable signed attempt and enter ambiguous-broadcast reconciliation.
	if c == nil || c.ec == nil || tx == nil {
		return errors.New("broadcast requires client and signed transaction")
	}
	raw, err := tx.MarshalBinary()
	if err != nil {
		return err
	}
	var returned common.Hash
	if err := c.ec.Client().CallContext(ctx, &returned, "eth_sendRawTransaction", hexutil.Encode(raw)); err != nil {
		return err
	}
	if returned != tx.Hash() {
		return fmt.Errorf("broadcast RPC returned transaction hash %s, expected %s; reconciliation required", returned.Hex(), tx.Hash().Hex())
	}
	return nil
}

func (c *Client) TransactionReceipt(ctx context.Context, txHash common.Hash) (*types.Receipt, error) {
	defer observability.ObserveLifecycleRPC6572(ctx)()
	return c.ec.TransactionReceipt(ctx, txHash)
}

func (c *Client) HeaderByNumber(ctx context.Context, number *big.Int) (*types.Header, error) {
	defer observability.ObserveLifecycleRPC6572(ctx)()
	return c.ec.HeaderByNumber(ctx, number)
}

func (c *Client) BlockNumber(ctx context.Context) (uint64, error) {
	defer observability.ObserveLifecycleRPC6572(ctx)()
	return c.ec.BlockNumber(ctx)
}

func (c *Client) CallContract(ctx context.Context, msg ethereum.CallMsg, blockNumber *big.Int) ([]byte, error) {
	defer observability.ObserveLifecycleRPC6572(ctx)()
	return c.ec.CallContract(ctx, msg, blockNumber)
}

// CodeAt and StorageAt complete the production AuthorityReader binding.
// Authority checks must use the explicitly pinned block, never latest/pending.
func (c *Client) CodeAt(ctx context.Context, address common.Address, blockNumber *big.Int) ([]byte, error) {
	defer observability.ObserveLifecycleRPC6572(ctx)()
	if c == nil || c.ec == nil || ctx == nil || blockNumber == nil || !blockNumber.IsUint64() {
		return nil, errors.New("authority code read requires client, context and explicit block")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return c.ec.CodeAt(ctx, address, blockNumber)
}

func (c *Client) StorageAt(ctx context.Context, address common.Address, slot common.Hash, blockNumber *big.Int) ([]byte, error) {
	defer observability.ObserveLifecycleRPC6572(ctx)()
	if c == nil || c.ec == nil || ctx == nil || blockNumber == nil || !blockNumber.IsUint64() {
		return nil, errors.New("authority storage read requires client, context and explicit block")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return c.ec.StorageAt(ctx, address, slot, blockNumber)
}

// ValidateChainID checks that the node's chain ID matches the expected value.
// This should be called once at startup before processing any transactions.
func ValidateChainID(ctx context.Context, client ChainClient, expected int64) error {
	// Iter556: fail closed before invoking an untrusted RPC implementation.
	if ctx == nil {
		return errors.New("chain ID validation requires context")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if expected <= 0 {
		return errors.New("chain ID validation requires positive expected chain ID")
	}
	if client == nil {
		return errors.New("chain ID validation requires client")
	}
	v := reflect.ValueOf(client)
	switch v.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		if v.IsNil() {
			return errors.New("chain ID validation requires non-nil client")
		}
	}
	got, err := client.ChainID(ctx)
	// Iter825: cancellation takes precedence even when a non-cooperative RPC
	// returns an unrelated transport failure or misleading network identity.
	if ctxErr := ctx.Err(); ctxErr != nil {
		return ctxErr
	}
	if err != nil {
		return fmt.Errorf("get chain id from node: %w", err)
	}
	if got == nil || !got.IsInt64() || got.Int64() != expected {
		return fmt.Errorf("chain ID mismatch: node reports %v, configured %d", got, expected)
	}
	return nil
}

// ERC20BalanceOf performs a safe read-only balanceOf(address) call. It returns
// the raw token unit balance and does not attempt formatting or decimals logic.
func ERC20BalanceOf(ctx context.Context, caller ContractCaller, token common.Address, holder common.Address) (*big.Int, error) {
	// Iter2406: validate the read boundary before invoking a potentially
	// non-cooperative provider. A typed-nil interface must not panic.
	if ctx == nil {
		return nil, errors.New("erc20 balanceOf requires context")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if nilSenderDependency499(caller) {
		return nil, errors.New("contract caller is not configured")
	}
	selector, _ := hex.DecodeString("70a08231")
	data := make([]byte, 4+32)
	copy(data[:4], selector)
	copy(data[4+12:], holder.Bytes())
	out, err := caller.CallContract(ctx, ethereum.CallMsg{To: &token, Data: data}, nil)
	// Iter2406: a provider that returns after cancellation must never supply
	// an apparently authorized balance, even when it returns valid ABI bytes.
	if ctxErr := ctx.Err(); ctxErr != nil {
		return nil, ctxErr
	}
	if err != nil {
		return nil, fmt.Errorf("erc20 balanceOf call failed: %w", err)
	}
	// ABI uint256 is exactly one 32-byte word. Taking the final word of a
	// longer payload silently accepts malformed or concatenated RPC results.
	if len(out) != 32 {
		return nil, fmt.Errorf("erc20 balanceOf returned %d bytes, want exactly 32", len(out))
	}
	return new(big.Int).SetBytes(out), nil
}
