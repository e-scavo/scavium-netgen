package chain

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// Iter514: production reservations must observe externally consumed pending nonces.
func TestLive514PendingNonceAdvancesWithExternalWallet(t *testing.T) {
	client := &pendingNonceFixture504{fakeClient: &fakeClient{nonce: 1}, pending: 20}
	nm := NewNonceManager(client, common.Address{})
	nm.RequirePendingNonce()
	first, err := nm.Next(context.Background())
	if err != nil || first != 20 {
		t.Fatalf("first %d %v", first, err)
	}
	client.pending = 29
	second, err := nm.Next(context.Background())
	if err != nil || second != 29 {
		t.Fatalf("external pending advance %d %v", second, err)
	}
	if client.pendingCalls != 2 || client.nonceCalls != 0 {
		t.Fatalf("pending %d latest %d", client.pendingCalls, client.nonceCalls)
	}
}

// Iter515: a lagging pending endpoint must not roll the local nonce backwards.
func TestLive515LaggingPendingNonceCannotReuseLocalReservation(t *testing.T) {
	client := &pendingNonceFixture504{fakeClient: &fakeClient{}, pending: 12}
	nm := NewNonceManager(client, common.Address{})
	nm.RequirePendingNonce()
	for i := uint64(12); i < 16; i++ {
		n, err := nm.Next(context.Background())
		if err != nil || n != i {
			t.Fatalf("nonce %d: got %d err %v", i, n, err)
		}
	}
	if client.pendingCalls != 4 {
		t.Fatalf("pending calls %d", client.pendingCalls)
	}
}

// Iter516: an RPC failure after a successful seed must fail closed rather than
// consume a cached nonce; the next successful call must remain monotonic.
func TestLive516PendingRefreshFailureDoesNotConsumeNonce(t *testing.T) {
	client := &pendingNonceFixture504{fakeClient: &fakeClient{}, pending: 8}
	nm := NewNonceManager(client, common.Address{})
	nm.RequirePendingNonce()
	n, err := nm.Next(context.Background())
	if err != nil || n != 8 {
		t.Fatalf("initial nonce %d %v", n, err)
	}
	client.pendingErr = errors.New("RPC unavailable")
	if _, err := nm.Next(context.Background()); err == nil {
		t.Fatal("cached nonce used during pending RPC outage")
	}
	client.pendingErr = nil
	n, err = nm.Next(context.Background())
	if err != nil || n != 9 {
		t.Fatalf("recovered nonce %d %v", n, err)
	}
}

func TestLive516ConcurrentNonceReservationsUnique(t *testing.T) {
	// The production mutex must serialize reservations and their pending refresh.
	client := &pendingNonceFixture504{fakeClient: &fakeClient{}, pending: 40}
	nm := NewNonceManager(client, common.Address{})
	nm.RequirePendingNonce()
	const workers = 16
	var wg sync.WaitGroup
	results := make(chan uint64, workers)
	errs := make(chan error, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			n, err := nm.Next(context.Background())
			if err != nil {
				errs <- err
				return
			}
			results <- n
		}()
	}
	wg.Wait()
	close(results)
	close(errs)
	for err := range errs {
		t.Fatalf("nonce reservation: %v", err)
	}
	seen := map[uint64]bool{}
	for n := range results {
		if n < 40 || n >= 40+workers || seen[n] {
			t.Fatalf("invalid/duplicate nonce %d", n)
		}
		seen[n] = true
	}
	if len(seen) != workers || client.pendingCalls != workers {
		t.Fatalf("reserved %d, pending RPC %d", len(seen), client.pendingCalls)
	}
}
