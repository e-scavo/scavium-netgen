package chain

import (
	"context"
	"fmt"
	"math"
	"sync"

	"github.com/ethereum/go-ethereum/common"
)

// NonceManager tracks the next pending nonce for a single faucet address.
// On the first call (or after Reset) it fetches the pending nonce from the node
// via the node; subsequent non-live calls increment a local counter to avoid repeated RPC
// round-trips.  Safe for concurrent use.
type NonceManager struct {
	mu      sync.Mutex
	client  ChainClient
	address common.Address
	next    uint64
	seeded  bool
	// highWater keeps prior live reservations across Reset and reconfiguration.
	highWater bool
	// requirePending forbids latest-confirmed nonce fallback in live payouts.
	requirePending bool
}

// NewNonceManager creates a NonceManager for address.  No RPC call is made
// until Next is first called.
func NewNonceManager(client ChainClient, address common.Address) *NonceManager {
	return &NonceManager{client: client, address: address}
}

// RequirePendingNonce enables fail-closed pending-nonce selection for live payouts.
// Configure before the nonce manager is used.
func (nm *NonceManager) RequirePendingNonce() {
	if nm == nil {
		return
	}
	nm.mu.Lock()
	nm.requirePending = true
	// Never discard already allocated nonces when switching to strict mode.
	nm.seeded = false
	nm.mu.Unlock()
}

// Next reserves the next nonce. Live mode refreshes the pending RPC nonce on
// every call and advances monotonically; test/compatibility mode seeds once.
func (nm *NonceManager) Next(ctx context.Context) (uint64, error) {
	if nm == nil {
		return 0, fmt.Errorf("nonce manager is nil")
	}
	nm.mu.Lock()
	defer nm.mu.Unlock()

	if nm == nil || nilSenderDependency499(nm.client) {
		return 0, fmt.Errorf("nonce manager requires client")
	}
	if ctx == nil {
		return 0, fmt.Errorf("nonce manager requires context")
	}
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if !nm.seeded || nm.requirePending {
		var nonce uint64
		var err error
		// Iter502: the confirmed/latest nonce can lag transactions already
		// accepted into the mempool. Production RPCs expose PendingNonceAt.
		if pending, ok := nm.client.(PendingNonceClient); ok {
			// Iter2408: a nil embedded pending-RPC implementation may
			// satisfy the interface while its method dispatch panics. Never
			// downgrade to confirmed nonce in this ambiguous live boundary.
			if nilSenderDependency499(pending) {
				return 0, fmt.Errorf("pending nonce RPC is not configured")
			}
			nonce, err = pending.PendingNonceAt(ctx, nm.address)
		} else {
			if nm.requirePending {
				return 0, fmt.Errorf("pending nonce RPC is required for live payouts")
			}
			// Compatibility for lightweight ChainClient implementations.
			nonce, err = nm.client.NonceAt(ctx, nm.address, nil)
		}
		// Iter2496: an uncooperative nonce RPC can cancel the caller and
		// return a different transport error. Preserve the cancellation
		// cause before exposing RPC failure; neither case reserves a nonce.
		if ctxErr := ctx.Err(); ctxErr != nil {
			return 0, ctxErr
		}
		if err != nil {
			return 0, fmt.Errorf("fetch account nonce: %w", err)
		}
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		// Iter514: in live mode re-read pending state for every reservation.
		// Another process or wallet can consume nonces after our first seed.
		// Never move backwards if an RPC is lagging our local reservations.
		if (!nm.seeded && !nm.highWater) || nonce > nm.next {
			nm.next = nonce
		}
		nm.seeded = true
	}
	// Iter503: never wrap a uint64 nonce back to zero.
	if nm.next == math.MaxUint64 {
		return 0, fmt.Errorf("account nonce exhausted")
	}
	v := nm.next
	previousHighWater := nm.highWater
	nm.next++
	nm.highWater = true
	// Iter2499: cancellation may occur after the final RPC check but while
	// the reservation is being committed locally. A direct NonceManager caller
	// (not only EthSender) must never receive a reserved nonce on a dead
	// context. Undo the increment while holding the manager lock; no other
	// caller can observe or consume this provisional reservation.
	if err := ctx.Err(); err != nil {
		nm.next = v
		nm.highWater = previousHighWater
		return 0, err
	}
	return v, nil
}

// Reset forces the next Next call to re-fetch the pending nonce from the node.
// In strict live mode the previously allocated high-water mark is retained:
// an RPC lag must never cause reuse of a previously broadcast nonce.
// Non-live compatibility mode may re-seed from the node after a safe failure.
func (nm *NonceManager) Reset() {
	if nm == nil {
		return
	}
	nm.mu.Lock()
	nm.seeded = false
	if !nm.requirePending {
		nm.highWater = false
	}
	nm.mu.Unlock()
}

// ReleaseUnbroadcast rolls back the most recent reservation only when the
// transaction was never submitted and no signed attempt was persisted.
// The caller must serialize its own signing flow; an older or concurrent
// reservation can never be released through this method.
func (nm *NonceManager) ReleaseUnbroadcast(nonce uint64) bool {
	if nm == nil {
		return false
	}
	nm.mu.Lock()
	defer nm.mu.Unlock()
	if !nm.highWater || !nm.seeded || nm.next == 0 || nm.next-1 != nonce {
		return false
	}
	nm.next = nonce
	// Keep the local high-water barrier at the previous reservation, if any.
	// A fresh pending RPC query remains mandatory in strict live mode.
	nm.highWater = true
	return true
}
