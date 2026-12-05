package chain

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/url"
	"reflect"
	"syscall"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/rpc"
)

// WatcherReadFallback6388 gives the watcher an opt-in, read-only path to a
// secondary RPC after a transport failure. It neither owns the selected
// primary connection nor changes the sender's RPC, nonce or broadcast path.
// A secondary is re-authenticated against the start-up genesis and an older
// canonical header on EACH attempted fallback. A mismatch fails closed.
// This is a conservative availability mechanism, NOT a proof of EVM finality.
type WatcherReadFallback6388 struct {
	primary         ChainClient
	primaryHeaders  CanonicalHeaderClient
	urls            []string
	expectedChainID int64
	genesis         common.Hash
	anchorHeight    uint64
	anchor          common.Hash
	factory         ClientFactory
}

var _ ChainClient = (*WatcherReadFallback6388)(nil)
var _ CanonicalHeaderClient = (*WatcherReadFallback6388)(nil)

// NewWatcherReadFallback6388 constructs the watcher-only read adapter. Its
// primary is the already selected client, which must remain owned by App.
func NewWatcherReadFallback6388(ctx context.Context, primary ChainClient, urls []string, expectedChainID int64, depth uint64) (*WatcherReadFallback6388, error) {
	return newWatcherReadFallback6388(ctx, primary, urls, expectedChainID, depth, func(ctx context.Context, endpoint string) (ClosableChainClient, error) {
		return NewClient(ctx, endpoint)
	})
}

func newWatcherReadFallback6388(ctx context.Context, primary ChainClient, urls []string, expectedChainID int64, depth uint64, factory ClientFactory) (*WatcherReadFallback6388, error) {
	if ctx == nil {
		return nil, errors.New("watcher RPC failover requires context")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if isNilChainClient803(primary) || factory == nil || expectedChainID <= 0 || depth == 0 {
		return nil, errors.New("watcher RPC failover requires valid primary, factory, chain ID and safety depth")
	}
	headers, ok := primary.(CanonicalHeaderClient)
	if !ok || nilWatcherHeaders6388(headers) {
		return nil, errors.New("watcher RPC failover requires canonical headers")
	}
	unique := CandidateRPCURLs("", urls)
	if len(unique) == 0 {
		return nil, errors.New("watcher RPC failover requires a secondary endpoint")
	}
	if err := ValidateChainID(ctx, primary, expectedChainID); err != nil {
		return nil, fmt.Errorf("watcher primary chain identity: %w", err)
	}
	genesis, err := watcherHeader6388(ctx, headers, 0)
	if err != nil {
		return nil, fmt.Errorf("watcher genesis anchor: %w", err)
	}
	tip, err := primary.BlockNumber(ctx)
	if err != nil {
		return nil, fmt.Errorf("watcher anchor height: %w", err)
	}
	anchorHeight := uint64(0)
	if tip >= depth {
		anchorHeight = tip - depth
	}
	anchor, err := watcherHeader6388(ctx, headers, anchorHeight)
	if err != nil {
		return nil, fmt.Errorf("watcher canonical anchor: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	genesisHash, err := PublishedCanonicalHeaderHash6488_18(ctx, headers, genesis)
	if err != nil {
		return nil, fmt.Errorf("watcher published genesis anchor: %w", err)
	}
	anchorHash, err := PublishedCanonicalHeaderHash6488_18(ctx, headers, anchor)
	if err != nil {
		return nil, fmt.Errorf("watcher published canonical anchor: %w", err)
	}
	return &WatcherReadFallback6388{primary: primary, primaryHeaders: headers, urls: unique, expectedChainID: expectedChainID, genesis: genesisHash, anchorHeight: anchorHeight, anchor: anchorHash, factory: factory}, nil
}

func nilWatcherHeaders6388(reader CanonicalHeaderClient) bool {
	if reader == nil {
		return true
	}
	v := reflect.ValueOf(reader)
	return v.Kind() == reflect.Pointer && v.IsNil()
}

var errWatcherValidation6388 = errors.New("watcher RPC fallback identity validation")

func watcherHeader6388(ctx context.Context, reader CanonicalHeaderClient, n uint64) (*types.Header, error) {
	if ctx == nil {
		return nil, errors.New("nil context")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	h, err := reader.HeaderByNumber(ctx, new(big.Int).SetUint64(n))
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err != nil {
		return nil, err
	}
	if h == nil || h.Number == nil || !h.Number.IsUint64() || h.Number.Uint64() != n {
		return nil, fmt.Errorf("canonical header %d missing or contradictory", n)
	}
	return h, nil
}

// Only transport outages permit fallback. Semantic RPC failures (in particular
// ethereum.NotFound for a pending transaction) must NOT switch endpoints.
func watcherTransport6388(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}
	var httpErr rpc.HTTPError
	if errors.As(err, &httpErr) {
		return httpErr.StatusCode == 429 || httpErr.StatusCode >= 500
	}
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		return watcherTransport6388(urlErr.Err)
	}
	var netErr net.Error
	if errors.As(err, &netErr) {
		return true
	}
	return errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, syscall.ECONNRESET) || errors.Is(err, syscall.ECONNREFUSED) || errors.Is(err, syscall.EHOSTUNREACH) || errors.Is(err, syscall.ENETUNREACH) || errors.Is(err, syscall.EPIPE)
}

// Read each standby within the caller's context and close it before returning.
// Never fall through to a differently identified chain or a divergent anchor.
func (c *WatcherReadFallback6388) fallback(ctx context.Context, operation string, primaryErr error, read func(ChainClient) (any, error)) (any, error) {
	if ctx == nil {
		return nil, errors.New("watcher fallback requires context")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !watcherTransport6388(primaryErr) {
		return nil, primaryErr
	}
	errorsSeen := []error{fmt.Errorf("primary %s: %w", operation, primaryErr)}
	for _, endpoint := range c.urls {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		candidate, err := c.factory(ctx, endpoint)
		if err != nil {
			if !nilSenderDependency499(candidate) {
				candidate.Close()
			}
			if !watcherTransport6388(err) {
				return nil, fmt.Errorf("watcher fallback dial %q: %w", endpoint, err)
			}
			errorsSeen = append(errorsSeen, fmt.Errorf("fallback %q: %w", endpoint, err))
			continue
		}
		if nilSenderDependency499(candidate) {
			return nil, fmt.Errorf("watcher fallback %q returned nil client", endpoint)
		}
		val, readErr := func() (any, error) {
			defer candidate.Close()
			if err := ValidateChainID(ctx, candidate, c.expectedChainID); err != nil {
				return nil, fmt.Errorf("%w: fallback chain identity: %v", errWatcherValidation6388, err)
			}
			headers, ok := candidate.(CanonicalHeaderClient)
			if !ok || nilWatcherHeaders6388(headers) {
				return nil, fmt.Errorf("%w: fallback lacks canonical headers", errWatcherValidation6388)
			}
			genesis, err := watcherHeader6388(ctx, headers, 0)
			if err != nil {
				return nil, fmt.Errorf("%w: fallback genesis: %v", errWatcherValidation6388, err)
			}
			genesisHash, publishedErr := PublishedCanonicalHeaderHash6488_18(ctx, headers, genesis)
			if publishedErr != nil {
				return nil, fmt.Errorf("%w: fallback published genesis: %v", errWatcherValidation6388, publishedErr)
			}
			if genesisHash != c.genesis {
				return nil, fmt.Errorf("%w: fallback genesis mismatch", errWatcherValidation6388)
			}
			anchor, err := watcherHeader6388(ctx, headers, c.anchorHeight)
			if err != nil {
				return nil, fmt.Errorf("%w: fallback anchor: %v", errWatcherValidation6388, err)
			}
			anchorHash, publishedErr := PublishedCanonicalHeaderHash6488_18(ctx, headers, anchor)
			if publishedErr != nil {
				return nil, fmt.Errorf("%w: fallback published anchor: %v", errWatcherValidation6388, publishedErr)
			}
			if anchorHash != c.anchor {
				return nil, fmt.Errorf("%w: fallback canonical anchor mismatch", errWatcherValidation6388)
			}
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			return read(candidate)
		}()
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if readErr == nil {
			return val, nil
		}
		// Only transient failures during the actual read are eligible for another
		// endpoint. Identity checks are never retried against an unrelated node.
		if !watcherTransport6388(readErr) || isAnchorOrIdentity6388(readErr) {
			return nil, fmt.Errorf("watcher fallback %q: %w", endpoint, readErr)
		}
		errorsSeen = append(errorsSeen, fmt.Errorf("fallback %q: %w", endpoint, readErr))
	}
	return nil, fmt.Errorf("watcher read %s: fallback exhausted: %w", operation, errors.Join(errorsSeen...))
}

// Conservative rule: validation errors must not be interpreted as transport
// outages even if an underlying dialer wraps an I/O error.
func isAnchorOrIdentity6388(err error) bool {
	return errors.Is(err, errWatcherValidation6388)
}

func (c *WatcherReadFallback6388) TransactionReceipt(ctx context.Context, hash common.Hash) (*types.Receipt, error) {
	if ctx == nil {
		return nil, errors.New("nil context")
	}
	v, err := c.primary.TransactionReceipt(ctx, hash)
	if err == nil {
		return v, nil
	}
	result, err := c.fallback(ctx, "receipt", err, func(node ChainClient) (any, error) { return node.TransactionReceipt(ctx, hash) })
	if err != nil {
		return nil, err
	}
	receipt, _ := result.(*types.Receipt)
	return receipt, nil
}
func (c *WatcherReadFallback6388) HeaderByNumber(ctx context.Context, number *big.Int) (*types.Header, error) {
	if ctx == nil {
		return nil, errors.New("nil context")
	}
	h, err := c.primaryHeaders.HeaderByNumber(ctx, number)
	if err == nil {
		return h, nil
	}
	result, err := c.fallback(ctx, "header", err, func(node ChainClient) (any, error) { return node.(CanonicalHeaderClient).HeaderByNumber(ctx, number) })
	if err != nil {
		return nil, err
	}
	header, _ := result.(*types.Header)
	return header, nil
}

// CanonicalRPCBlockByNumber6488_18 is a read-only, identity-fenced companion
// to HeaderByNumber. The secondary uses the same validated fallback rules.
func (c *WatcherReadFallback6388) CanonicalRPCBlockByNumber6488_18(ctx context.Context, number *big.Int) (CanonicalRPCBlock6488_18, error) {
	var zero CanonicalRPCBlock6488_18
	if ctx == nil || c == nil || number == nil {
		return zero, errors.New("watcher published block requires context and height")
	}
	if err := ctx.Err(); err != nil {
		return zero, err
	}
	published, ok := c.primary.(CanonicalRPCBlockReader6488_18)
	if !ok {
		// Compatibility with in-memory test doubles. Production requires the
		// raw published hash and never uses an inferred header hash.
		header, err := c.HeaderByNumber(ctx, number)
		if err != nil {
			return zero, err
		}
		if header == nil || header.Number == nil || header.Number.Cmp(number) != 0 {
			return zero, errors.New("watcher test header invalid")
		}
		return CanonicalRPCBlock6488_18{Hash: header.Hash(), Header: header}, nil
	}
	block, err := published.CanonicalRPCBlockByNumber6488_18(ctx, number)
	if err == nil {
		return block, nil
	}
	result, err := c.fallback(ctx, "published-block", err, func(node ChainClient) (any, error) {
		reader, ok := node.(CanonicalRPCBlockReader6488_18)
		if !ok {
			return nil, fmt.Errorf("%w: secondary does not expose published block identity", errWatcherValidation6388)
		}
		return reader.CanonicalRPCBlockByNumber6488_18(ctx, number)
	})
	if err != nil {
		return zero, err
	}
	value, ok := result.(CanonicalRPCBlock6488_18)
	if !ok {
		return zero, errors.New("watcher published block fallback returned invalid type")
	}
	return value, nil
}

func (c *WatcherReadFallback6388) BlockNumber(ctx context.Context) (uint64, error) {
	if ctx == nil {
		return 0, errors.New("nil context")
	}
	n, err := c.primary.BlockNumber(ctx)
	if err == nil {
		return n, nil
	}
	result, err := c.fallback(ctx, "height", err, func(node ChainClient) (any, error) { return node.BlockNumber(ctx) })
	if err != nil {
		return 0, err
	}
	return result.(uint64), nil
}

// Other chain operations deliberately do not gain failover behavior.
func (c *WatcherReadFallback6388) ChainID(ctx context.Context) (*big.Int, error) {
	return c.primary.ChainID(ctx)
}
func (c *WatcherReadFallback6388) BalanceAt(ctx context.Context, addr common.Address, n *big.Int) (*big.Int, error) {
	return c.primary.BalanceAt(ctx, addr, n)
}
func (c *WatcherReadFallback6388) NonceAt(ctx context.Context, addr common.Address, n *big.Int) (uint64, error) {
	return c.primary.NonceAt(ctx, addr, n)
}
func (c *WatcherReadFallback6388) SuggestGasPrice(ctx context.Context) (*big.Int, error) {
	return c.primary.SuggestGasPrice(ctx)
}
func (*WatcherReadFallback6388) SendTransaction(context.Context, *types.Transaction) error {
	return errors.New("watcher read fallback never broadcasts transactions")
}
