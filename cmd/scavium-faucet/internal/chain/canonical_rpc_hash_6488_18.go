package chain

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"reflect"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/core/types"
)

// CanonicalRPCBlock6488_18 preserves both the published block hash and the
// decoded Ethereum header from the *same* eth_getBlockByNumber response.
// Besu BFT networks may use consensus-specific block hashing: the generic
// go-ethereum Header.Hash() is not necessarily the block hash returned by RPC.
type CanonicalRPCBlock6488_18 struct {
	Hash   common.Hash
	Header *types.Header
}

// CanonicalRPCBlockReader6488_18 is an optional read-only capability. All
// production chain.Client instances implement it. Legacy in-memory mocks
// continue to use Header.Hash(), preserving existing negative fixtures.
type CanonicalRPCBlockReader6488_18 interface {
	CanonicalRPCBlockByNumber6488_18(context.Context, *big.Int) (CanonicalRPCBlock6488_18, error)
}

// CanonicalRPCBlockByNumber6488_18 obtains the server-published block identity
// without recomputing a consensus-specific hash from generic header fields.
// It never sends a transaction or authorizes payment by itself.
func (c *Client) CanonicalRPCBlockByNumber6488_18(ctx context.Context, number *big.Int) (CanonicalRPCBlock6488_18, error) {
	var zero CanonicalRPCBlock6488_18
	if ctx == nil || c == nil || c.ec == nil || number == nil || number.Sign() < 0 || !number.IsUint64() {
		return zero, errors.New("canonical RPC block requires a valid client, context and height")
	}
	if err := ctx.Err(); err != nil {
		return zero, err
	}
	var raw json.RawMessage
	if err := c.ec.Client().CallContext(ctx, &raw, "eth_getBlockByNumber", hexutil.EncodeBig(number), false); err != nil {
		return zero, fmt.Errorf("read published canonical block: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return zero, err
	}
	if len(raw) == 0 || string(raw) == "null" {
		return zero, errors.New("published canonical block missing")
	}
	var metadata struct {
		Hash   *common.Hash `json:"hash"`
		Number *hexutil.Big `json:"number"`
	}
	if err := json.Unmarshal(raw, &metadata); err != nil {
		return zero, fmt.Errorf("decode canonical block identity: %w", err)
	}
	var header types.Header
	if err := json.Unmarshal(raw, &header); err != nil {
		return zero, fmt.Errorf("decode canonical block header: %w", err)
	}
	if metadata.Hash == nil || *metadata.Hash == (common.Hash{}) || metadata.Number == nil ||
		(*big.Int)(metadata.Number).Cmp(number) != 0 || header.Number == nil || header.Number.Cmp(number) != 0 {
		return zero, errors.New("published canonical block missing or contradictory identity")
	}
	return CanonicalRPCBlock6488_18{Hash: *metadata.Hash, Header: &header}, nil
}

// PublishedCanonicalHeaderHash6488_18 links a separately obtained header to a
// fresh published block response. The deep equality is intentional: it prevents
// a provider from mixing hashes and header fields from two different blocks at
// the same height. A missing/malformed/mismatched RPC result fails closed.
func PublishedCanonicalHeaderHash6488_18(ctx context.Context, reader CanonicalHeaderClient, header *types.Header) (common.Hash, error) {
	if ctx == nil || reader == nil || header == nil || header.Number == nil || header.Number.Sign() < 0 || !header.Number.IsUint64() {
		return common.Hash{}, errors.New("canonical block header is missing or malformed")
	}
	if err := ctx.Err(); err != nil {
		return common.Hash{}, err
	}
	if published, ok := reader.(CanonicalRPCBlockReader6488_18); ok {
		block, err := published.CanonicalRPCBlockByNumber6488_18(ctx, new(big.Int).Set(header.Number))
		if ctxErr := ctx.Err(); ctxErr != nil {
			return common.Hash{}, ctxErr
		}
		if err != nil {
			return common.Hash{}, err
		}
		if block.Hash == (common.Hash{}) || block.Header == nil || block.Header.Number == nil ||
			block.Header.Number.Cmp(header.Number) != 0 || !reflect.DeepEqual(block.Header, header) {
			return common.Hash{}, errors.New("canonical RPC header and published block fields disagree")
		}
		return block.Hash, nil
	}
	// Historical deterministic mocks without raw RPC capability use the
	// Ethereum header hash; production clients never take this branch.
	return header.Hash(), nil
}

// MatchCanonicalHeader6488_18 checks height and independently corroborates the
// receipt hash with a canonical block read. It does NOT replace receipt
// re-reading, confirmation depth, chain-ID fences or journal ownership checks.
func MatchCanonicalHeader6488_18(ctx context.Context, reader CanonicalHeaderClient, header *types.Header, height *big.Int, receiptHash common.Hash) (bool, error) {
	if height == nil || height.Sign() < 0 || !height.IsUint64() || receiptHash == (common.Hash{}) ||
		header == nil || header.Number == nil || header.Number.Cmp(height) != 0 {
		return false, nil
	}
	hash, err := PublishedCanonicalHeaderHash6488_18(ctx, reader, header)
	if err != nil {
		return false, err
	}
	return hash == receiptHash, nil
}

// canonicalMatched6488_18 is used by existing fail-closed reconciliation
// branches, where any RPC uncertainty must refuse durable payment resolution.
func canonicalMatched6488_18(ctx context.Context, reader CanonicalHeaderClient, header *types.Header, height *big.Int, expected common.Hash) bool {
	match, err := MatchCanonicalHeader6488_18(ctx, reader, header, height, expected)
	return err == nil && match && ctx.Err() == nil
}
