package chain

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/ethereum/go-ethereum/rpc"
)

func TestRPC2407DialRejectsInvalidBoundaryWithoutDial(t *testing.T) {
	calls := 0
	dial := func(context.Context, string) (*ethclient.Client, error) { calls++; return nil, nil }
	if _, err := dialClient2407(nil, "unused", dial); err == nil {
		t.Fatal("nil context accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := dialClient2407(ctx, "unused", dial); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled: %v", err)
	}
	if _, err := dialClient2407(context.Background(), "unused", nil); err == nil {
		t.Fatal("nil dialer accepted")
	}
	if calls != 0 {
		t.Fatalf("unexpected dials: %d", calls)
	}
}

func TestRPC2407DialRejectsLateCancellationAndErrorWithClient(t *testing.T) {
	for _, withError := range []bool{false, true} {
		ctx, cancel := context.WithCancel(context.Background())
		// An in-process RPC is sufficient: no blockchain, socket or funds required.
		dial := func(context.Context, string) (*ethclient.Client, error) {
			conn := rpc.DialInProc(rpc.NewServer())
			cancel()
			if withError {
				return ethclient.NewClient(conn), errors.New("late transport error")
			}
			return ethclient.NewClient(conn), nil
		}
		client, err := dialClient2407(ctx, "inproc", dial)
		if client != nil || !errors.Is(err, context.Canceled) {
			t.Fatalf("error=%v client=%v", err, client)
		}
	}
}

func TestRPC2407DialRejectsNilSuccessfulClientAndErrorWithClient(t *testing.T) {
	if _, err := dialClient2407(context.Background(), "inproc", func(context.Context, string) (*ethclient.Client, error) { return nil, nil }); err == nil {
		t.Fatal("nil successful dial accepted")
	}
	sentinel := errors.New("dial failed")
	_, err := dialClient2407(context.Background(), "inproc", func(context.Context, string) (*ethclient.Client, error) {
		return ethclient.NewClient(rpc.DialInProc(rpc.NewServer())), sentinel
	})
	if !errors.Is(err, sentinel) {
		t.Fatalf("dial error not preserved: %v", err)
	}
}
