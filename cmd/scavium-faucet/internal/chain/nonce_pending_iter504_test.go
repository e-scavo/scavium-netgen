package chain

import (
	"context"
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

type pendingNonceFixture504 struct {
	*fakeClient
	pending      uint64
	pendingErr   error
	pendingCalls int
}

func (f *pendingNonceFixture504) PendingNonceAt(_ context.Context, _ common.Address) (uint64, error) {
	f.pendingCalls++
	return f.pending, f.pendingErr
}

func TestNonce502PrefersPendingOverLatest(t *testing.T) {
	client := &pendingNonceFixture504{fakeClient: &fakeClient{nonce: 7}, pending: 11}
	nm := NewNonceManager(client, common.Address{})
	first, err := nm.Next(context.Background())
	if err != nil || first != 11 {
		t.Fatalf("pending nonce: %d %v", first, err)
	}
	second, err := nm.Next(context.Background())
	if err != nil || second != 12 {
		t.Fatalf("next nonce: %d %v", second, err)
	}
	if client.pendingCalls != 1 || client.nonceCalls != 0 {
		t.Fatalf("pending %d latest %d", client.pendingCalls, client.nonceCalls)
	}
	nm.Reset()
	client.pending = 19
	third, err := nm.Next(context.Background())
	if err != nil || third != 19 || client.pendingCalls != 2 {
		t.Fatalf("reset nonce %d err %v calls %d", third, err, client.pendingCalls)
	}
}

func TestNonce503PendingFailureDoesNotFallbackToLatest(t *testing.T) {
	client := &pendingNonceFixture504{fakeClient: &fakeClient{nonce: 4}, pendingErr: errors.New("pending RPC unavailable")}
	nm := NewNonceManager(client, common.Address{})
	if _, err := nm.Next(context.Background()); err == nil {
		t.Fatal("pending RPC failure must fail closed")
	}
	if client.nonceCalls != 0 {
		t.Fatal("must not silently fallback to latest nonce")
	}
}

func TestNonce503RejectsOverflow(t *testing.T) {
	client := &pendingNonceFixture504{fakeClient: &fakeClient{}, pending: math.MaxUint64}
	nm := NewNonceManager(client, common.Address{})
	if _, err := nm.Next(context.Background()); err == nil || !strings.Contains(err.Error(), "exhausted") {
		t.Fatalf("overflow: %v", err)
	}
	if _, err := nm.Next(context.Background()); err == nil {
		t.Fatal("overflow retry accepted")
	}
}

func TestNonce504InvalidContextAndNilReceiver(t *testing.T) {
	var nilManager *NonceManager
	if _, err := nilManager.Next(context.Background()); err == nil {
		t.Fatal("nil manager accepted")
	}
	nilManager.Reset()
	client := &pendingNonceFixture504{fakeClient: &fakeClient{}, pending: 2}
	nm := NewNonceManager(client, common.Address{})
	if _, err := nm.Next(nil); err == nil {
		t.Fatal("nil context accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := nm.Next(ctx); err == nil {
		t.Fatal("cancelled context accepted")
	}
	if client.pendingCalls != 0 {
		t.Fatal("invalid context accessed RPC")
	}
}
