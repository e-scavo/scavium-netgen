package sqlite

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"
)

func TestRecovery807DirectOperatorRejectsNilStoreAndContext(t *testing.T) {
	var missing *Store
	if err := missing.InspectRecordAndResolveConfirmedFenced(context.Background(), nil, "claim", 2, ReconciliationFence{}); err == nil || !strings.Contains(err.Error(), "store") {
		t.Fatalf("missing store: %v", err)
	}
	s := openTempStore(t)
	defer s.Close()
	if err := s.InspectRecordAndResolveConfirmedFenced(nil, nil, "claim", 2, ReconciliationFence{}); err == nil || !strings.Contains(err.Error(), "context") {
		t.Fatalf("missing context: %v", err)
	}
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	if err := s.InspectRecordAndResolveConfirmedFenced(canceled, nil, "claim", 2, ReconciliationFence{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled context: %v", err)
	}
}

func TestRecovery807OperatorPathsRejectTypedNilRPCBeforeFence(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	var rpc *reconciliationRPC86
	var client chain.ChainClient = rpc
	ctx := context.Background()
	paths := []struct {
		name string
		call func() error
	}{
		{"fenced", func() error {
			_, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, client, 2, ReconciliationFence{Owner: "boundary-807", Generation: 1}, 1)
			return err
		}},
		{"one-shot", func() error {
			_, err := s.ReconcileConfirmedSignedTransactionsOnce345(ctx, client, 2, "boundary-807", time.Minute, 1)
			return err
		}},
		{"renewing", func() error {
			_, err := s.ReconcileConfirmedSignedTransactionsRenewing348(ctx, client, 2, "boundary-807", time.Second, 1)
			return err
		}},
		{"direct", func() error {
			return s.InspectRecordAndResolveConfirmedFenced(ctx, client, "claim", 2, ReconciliationFence{})
		}},
	}
	for _, p := range paths {
		t.Run(p.name, func(t *testing.T) {
			if err := p.call(); err == nil {
				t.Fatal("typed-nil RPC accepted")
			}
			token, err := s.AcquireReconciliationFence(ctx, "boundary-807-check", time.Minute)
			if err != nil {
				t.Fatalf("failed operation acquired fence: %v", err)
			}
			if err := s.ReleaseReconciliationFence(ctx, *token); err != nil {
				t.Fatal(err)
			}
		})
	}
}
