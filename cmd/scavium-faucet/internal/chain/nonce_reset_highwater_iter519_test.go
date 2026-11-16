package chain

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// Iter517: Reset after a live signing/journal failure must not permit reuse of
// a nonce already reserved while a pending RPC endpoint is lagging.
func TestLive517ResetPreservesAllocatedNonceHighWater(t *testing.T) {
	client := &pendingNonceFixture504{fakeClient: &fakeClient{}, pending: 50}
	nm := NewNonceManager(client, common.Address{})
	nm.RequirePendingNonce()
	for i := uint64(50); i < 53; i++ {
		n, err := nm.Next(context.Background())
		if err != nil || n != i {
			t.Fatalf("nonce %d: got %d err %v", i, n, err)
		}
	}
	nm.Reset()
	n, err := nm.Next(context.Background())
	if err != nil || n != 53 {
		t.Fatalf("reset reused nonce: %d %v", n, err)
	}
}

// Iter518: switching a manager that has already allocated nonces to strict
// pending mode must not erase reservations made before configuration.
func TestLive518EnableStrictModePreservesAllocatedHighWater(t *testing.T) {
	client := &pendingNonceFixture504{fakeClient: &fakeClient{}, pending: 20}
	nm := NewNonceManager(client, common.Address{})
	n, err := nm.Next(context.Background())
	if err != nil || n != 20 {
		t.Fatalf("initial nonce %d %v", n, err)
	}
	nm.RequirePendingNonce()
	n, err = nm.Next(context.Background())
	if err != nil || n != 21 {
		t.Fatalf("mode switch reused nonce: %d %v", n, err)
	}
}

// Iter519: failed strict refresh after Reset cannot consume a cached nonce;
// a recovered RPC still cannot move the manager backwards.
func TestLive519ResetRefreshFailureAndRecovery(t *testing.T) {
	client := &pendingNonceFixture504{fakeClient: &fakeClient{}, pending: 90}
	nm := NewNonceManager(client, common.Address{})
	nm.RequirePendingNonce()
	n, err := nm.Next(context.Background())
	if err != nil || n != 90 {
		t.Fatalf("initial nonce %d %v", n, err)
	}
	nm.Reset()
	client.pendingErr = errors.New("pending RPC unavailable")
	if _, err := nm.Next(context.Background()); err == nil {
		t.Fatal("expected strict pending RPC failure")
	}
	client.pendingErr = nil
	n, err = nm.Next(context.Background())
	if err != nil || n != 91 {
		t.Fatalf("recovery reused nonce: %d %v", n, err)
	}
	client.pending = 110
	nm.Reset()
	n, err = nm.Next(context.Background())
	if err != nil || n != 110 {
		t.Fatalf("external nonce advance: %d %v", n, err)
	}
}
