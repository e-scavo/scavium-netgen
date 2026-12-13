package app

import (
	"context"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"strings"
	"testing"
)

// Iter593: the final inventory gate is read-only and cannot permit a
// reservation to proceed when the canonical recovery has not cleared it.
func TestLiveRecoveryInventory594EmptyAndInvalid(t *testing.T) {
	store, err := testfixture.Open(t, filepath.Join(t.TempDir(), "inventory.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if err := verifyLiveRecoveryInventory592(context.Background(), store); err != nil {
		t.Fatal(err)
	}
	if err := verifyLiveRecoveryInventory592(nil, store); err == nil {
		t.Fatal("nil context accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := verifyLiveRecoveryInventory592(ctx, store); err != context.Canceled {
		t.Fatalf("cancelled: %v", err)
	}
	if err := verifyLiveRecoveryInventory592(context.Background(), nil); err == nil || !strings.Contains(err.Error(), "requires store") {
		t.Fatalf("nil store: %v", err)
	}
}
