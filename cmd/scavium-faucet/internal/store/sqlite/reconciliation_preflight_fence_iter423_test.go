package sqlite

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
)

func TestRenewingPreflight423FinalInspectionHoldsFence(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	rpc := &reconciliationRPC86{chainID: 31337, height: 102, receiptErr: ethereum.NotFound}
	inspected := false
	_, err := s.reconcileConfirmedSignedTransactionsRenewingWithCheck423(context.Background(), rpc, 3, "preflight-fence-423", time.Second, 1, func(ctx context.Context) error {
		inspected = true
		_, acquireErr := s.AcquireReconciliationFence(ctx, "competing-owner-423", time.Second)
		if acquireErr == nil {
			return errors.New("competing owner acquired active preflight fence")
		}
		if !strings.Contains(acquireErr.Error(), "fence") && !strings.Contains(acquireErr.Error(), "lease") {
			return acquireErr
		}
		return nil
	})
	if err != nil {
		t.Fatalf("preflight should hold lease until check completes: %v", err)
	}
	if !inspected {
		t.Fatal("final check not executed")
	}
	token, err := s.AcquireReconciliationFence(context.Background(), "after-preflight-423", time.Second)
	if err != nil {
		t.Fatalf("preflight did not release lease: %v", err)
	}
	if err := s.ReleaseReconciliationFence(context.Background(), *token); err != nil {
		t.Fatal(err)
	}
}

func TestRenewingPreflight423CheckErrorFailsAndReleases(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	rpc := &reconciliationRPC86{chainID: 31337, height: 102, receiptErr: ethereum.NotFound}
	sentinel := errors.New("unsafe inventory")
	_, err := s.reconcileConfirmedSignedTransactionsRenewingWithCheck423(context.Background(), rpc, 3, "preflight-error-423", time.Second, 1, func(context.Context) error { return sentinel })
	if !errors.Is(err, sentinel) {
		t.Fatalf("expected check failure: %v", err)
	}
	token, err := s.AcquireReconciliationFence(context.Background(), "after-error-423", time.Second)
	if err != nil {
		t.Fatalf("lease not released after error: %v", err)
	}
	if err := s.ReleaseReconciliationFence(context.Background(), *token); err != nil {
		t.Fatal(err)
	}
}
