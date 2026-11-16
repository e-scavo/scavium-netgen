package chain

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestRPC559RejectsInvalidSelectionWithoutDial(t *testing.T) {
	calls := 0
	factory := func(context.Context, string) (ClosableChainClient, error) {
		calls++
		return &fakeClient{chainID: 31337}, nil
	}
	cases := []struct {
		name    string
		ctx     context.Context
		id      int64
		factory ClientFactory
	}{
		{"nil context", nil, 31337, factory},
		{"invalid chain", context.Background(), 0, factory},
		{"nil factory", context.Background(), 31337, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := newValidatedClient(tc.ctx, "http://rpc", nil, tc.id, tc.factory)
			if err == nil {
				t.Fatal("expected error")
			}
		})
	}
	if calls != 0 {
		t.Fatalf("invalid selection dialed %d times", calls)
	}
}

func TestRPC560CancelledDialClosesConnectionAndStopsFailover(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	first := &fakeClient{chainID: 31337}
	calls := 0
	_, err := newValidatedClient(ctx, "http://first", []string{"http://second"}, 31337, func(context.Context, string) (ClosableChainClient, error) { calls++; cancel(); return first, nil })
	if !errors.Is(err, context.Canceled) || !first.closed || calls != 1 {
		t.Fatalf("err=%v closed=%v calls=%d", err, first.closed, calls)
	}
}

func TestRPC560FactoryErrorClosesPartialClientBeforeFallback(t *testing.T) {
	first := &fakeClient{chainID: 31337}
	second := &fakeClient{chainID: 31337}
	calls := 0
	selected, err := newValidatedClient(context.Background(), "http://first", []string{"http://second"}, 31337, func(context.Context, string) (ClosableChainClient, error) {
		calls++
		if calls == 1 {
			return first, errors.New("dial incomplete")
		}
		return second, nil
	})
	if err != nil || !first.closed || second.closed || selected.Client != second || calls != 2 {
		t.Fatalf("selected=%v err=%v closed=%v/%v calls=%d", selected.URL, err, first.closed, second.closed, calls)
	}
}

func TestRPC561TypedNilClientFallsBackWithoutPanic(t *testing.T) {
	var absent *fakeClient
	second := &fakeClient{chainID: 31337}
	calls := 0
	selected, err := newValidatedClient(context.Background(), "http://first", []string{"http://second"}, 31337, func(context.Context, string) (ClosableChainClient, error) {
		calls++
		if calls == 1 {
			return absent, nil
		}
		return second, nil
	})
	if err != nil || selected.Client != second || calls != 2 {
		t.Fatalf("selected=%v err=%v calls=%d", selected.URL, err, calls)
	}
}

func TestRPC561AllNilClientsReportFailure(t *testing.T) {
	_, err := newValidatedClient(context.Background(), "http://only", nil, 31337, func(context.Context, string) (ClosableChainClient, error) { var absent *fakeClient; return absent, nil })
	if err == nil || !strings.Contains(err.Error(), "nil client") {
		t.Fatalf("unexpected error: %v", err)
	}
}
