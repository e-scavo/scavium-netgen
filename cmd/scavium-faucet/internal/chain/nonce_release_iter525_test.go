package chain

import (
	"context"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

func TestLive523ReleaseUnbroadcastReusesSafeNonce(t *testing.T) {
	client := &pendingNonceFixture504{fakeClient: &fakeClient{}, pending: 70}
	nm := NewNonceManager(client, common.Address{})
	nm.RequirePendingNonce()
	n, err := nm.Next(context.Background())
	if err != nil || n != 70 {
		t.Fatalf("reserve: %d %v", n, err)
	}
	if !nm.ReleaseUnbroadcast(n) {
		t.Fatal("safe rollback rejected")
	}
	again, err := nm.Next(context.Background())
	if err != nil || again != n {
		t.Fatalf("safe nonce should be reusable: %d %v", again, err)
	}
}

func TestLive524ReleaseUnbroadcastCannotRollbackOlderReservation(t *testing.T) {
	client := &pendingNonceFixture504{fakeClient: &fakeClient{}, pending: 80}
	nm := NewNonceManager(client, common.Address{})
	nm.RequirePendingNonce()
	first, _ := nm.Next(context.Background())
	second, _ := nm.Next(context.Background())
	if nm.ReleaseUnbroadcast(first) {
		t.Fatal("older reservation was released")
	}
	if nm.ReleaseUnbroadcast(second + 1) {
		t.Fatal("future reservation was released")
	}
	third, err := nm.Next(context.Background())
	if err != nil || third != second+1 {
		t.Fatalf("highwater changed: %d %v", third, err)
	}
}

func TestLive525ReleaseUnbroadcastNilAndReset(t *testing.T) {
	var nilManager *NonceManager
	if nilManager.ReleaseUnbroadcast(1) {
		t.Fatal("nil manager released nonce")
	}
	client := &pendingNonceFixture504{fakeClient: &fakeClient{}, pending: 90}
	nm := NewNonceManager(client, common.Address{})
	nm.RequirePendingNonce()
	n, _ := nm.Next(context.Background())
	nm.Reset()
	if nm.ReleaseUnbroadcast(n) {
		t.Fatal("reset reservation should not be released")
	}
	next, err := nm.Next(context.Background())
	if err != nil || next != n+1 {
		t.Fatalf("reset reused reserved nonce: %d %v", next, err)
	}
}
