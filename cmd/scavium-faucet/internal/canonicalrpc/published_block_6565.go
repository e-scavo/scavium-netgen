// Package canonicalrpc preserves the canonical block identity published by RPC.
// Besu/QBFT block hashes must not be recomputed from generic Ethereum headers.
package canonicalrpc

import (
	"bytes"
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

var (
	ErrUnavailable    = errors.New("published canonical block capability unavailable")
	ErrMalformed      = errors.New("published canonical block missing or malformed")
	ErrHeaderMismatch = errors.New("canonical header and published block fields disagree")
)

// Block binds identity and header fields from one eth_getBlockByNumber response.
type Block struct {
	Hash   common.Hash
	Header *types.Header
}

// Reader is deliberately read-only. The historical method name keeps existing
// chain adapters source-compatible while funding can depend on this package.
type Reader interface {
	CanonicalRPCBlockByNumber6488_18(context.Context, *big.Int) (Block, error)
}

type Caller interface {
	CallContext(context.Context, interface{}, string, ...interface{}) error
}

// ReadBlock uses an explicit nonnegative height, never a pending block or a
// locally recomputed header hash. Null/malformed responses fail closed.
func ReadBlock(ctx context.Context, caller Caller, number *big.Int) (Block, error) {
	if ctx == nil || nilValue(caller) || !validNumber(number) {
		return Block{}, ErrUnavailable
	}
	if err := ctx.Err(); err != nil {
		return Block{}, err
	}
	var raw json.RawMessage
	if err := caller.CallContext(ctx, &raw, "eth_getBlockByNumber", hexutil.EncodeBig(number), false); err != nil {
		return Block{}, fmt.Errorf("read published canonical block: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return Block{}, err
	}
	return DecodeBlock(raw, number)
}

// DecodeBlock decodes the published hash and header from exactly the same JSON.
// It deliberately does not derive, normalize or guess a missing RPC hash.
func DecodeBlock(raw json.RawMessage, number *big.Int) (Block, error) {
	if !validNumber(number) || len(bytes.TrimSpace(raw)) == 0 || bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return Block{}, ErrMalformed
	}
	var metadata struct {
		Hash   *common.Hash `json:"hash"`
		Number *hexutil.Big `json:"number"`
	}
	if err := json.Unmarshal(raw, &metadata); err != nil {
		return Block{}, fmt.Errorf("%w: identity", ErrMalformed)
	}
	var header types.Header
	if err := json.Unmarshal(raw, &header); err != nil {
		return Block{}, fmt.Errorf("%w: header", ErrMalformed)
	}
	if metadata.Hash == nil || *metadata.Hash == (common.Hash{}) || metadata.Number == nil ||
		(*big.Int)(metadata.Number).Cmp(number) != 0 || header.Number == nil || header.Number.Cmp(number) != 0 {
		return Block{}, ErrMalformed
	}
	return Block{Hash: *metadata.Hash, Header: &header}, nil
}

// PublishedHeaderHash corroborates every header field against a fresh published
// response. A reader with no published identity is an error, never a fallback.
func PublishedHeaderHash(ctx context.Context, reader Reader, header *types.Header) (common.Hash, error) {
	if ctx == nil || nilValue(reader) {
		return common.Hash{}, ErrUnavailable
	}
	if header == nil || !validNumber(header.Number) {
		return common.Hash{}, ErrMalformed
	}
	if err := ctx.Err(); err != nil {
		return common.Hash{}, err
	}
	block, err := reader.CanonicalRPCBlockByNumber6488_18(ctx, new(big.Int).Set(header.Number))
	if ctxErr := ctx.Err(); ctxErr != nil {
		return common.Hash{}, ctxErr
	}
	if err != nil {
		return common.Hash{}, err
	}
	if block.Hash == (common.Hash{}) || block.Header == nil || !validNumber(block.Header.Number) {
		return common.Hash{}, ErrMalformed
	}
	if block.Header.Number.Cmp(header.Number) != 0 || !reflect.DeepEqual(block.Header, header) {
		return common.Hash{}, ErrHeaderMismatch
	}
	return block.Hash, nil
}

// MatchHeader does not replace chain identity, receipt rereads, confirmation
// depth, ownership, uniqueness or signature validation in its callers.
func MatchHeader(ctx context.Context, reader Reader, header *types.Header, height *big.Int, receiptHash common.Hash) (bool, error) {
	if !validNumber(height) || receiptHash == (common.Hash{}) || header == nil || header.Number == nil || header.Number.Cmp(height) != 0 {
		return false, nil
	}
	hash, err := PublishedHeaderHash(ctx, reader, header)
	if err != nil {
		return false, err
	}
	return hash == receiptHash, nil
}

func validNumber(number *big.Int) bool {
	return number != nil && number.Sign() >= 0 && number.IsUint64()
}

func nilValue(value interface{}) bool {
	if value == nil {
		return true
	}
	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return v.IsNil()
	}
	return false
}
