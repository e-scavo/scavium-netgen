package sqlite

import (
	"context"
	"sync"
	"testing"
	"time"
)

// Concurrent acquisition attempts must never displace a renewing owner, and
// transfer must become possible as soon as the owner explicitly releases.
func TestFence3763ConcurrentAcquisitionDuringHeartbeats(t *testing.T) {
	path := testDatabasePath(t, "contention-3763.db")
	owner, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Close()
	competitor, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer competitor.Close()
	ctx := context.Background()
	token, err := owner.AcquireReconciliationFence(ctx, "owner-3763", 3*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	start := make(chan struct{})
	stolen := make(chan error, 1)
	wg.Add(1)
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < 20; i++ {
			attempt, acquireErr := competitor.AcquireReconciliationFence(ctx, "competitor-3763", 3*time.Second)
			if acquireErr == nil {
				_ = competitor.ReleaseReconciliationFence(ctx, *attempt)
				stolen <- nil
				return
			}
		}
	}()
	close(start)
	for i := 0; i < 10; i++ {
		renewed, renewErr := owner.RenewReconciliationFence(ctx, *token, 3*time.Second)
		if renewErr != nil {
			wg.Wait()
			t.Fatalf("renewal %d: %v", i, renewErr)
		}
		if renewed.Generation != token.Generation || !renewed.ExpiresAt.After(token.ExpiresAt) {
			wg.Wait()
			t.Fatalf("renewal %d changed generation or did not extend expiry", i)
		}
		token = renewed
	}
	wg.Wait()
	select {
	case <-stolen:
		t.Fatal("competitor acquired live lease")
	default:
	}
	if err := owner.ReleaseReconciliationFence(ctx, *token); err != nil {
		t.Fatal(err)
	}
	successor, err := competitor.AcquireReconciliationFence(ctx, "competitor-3763", 3*time.Second)
	if err != nil {
		t.Fatalf("lease did not transfer: %v", err)
	}
	if successor.Generation <= token.Generation {
		t.Fatal("transfer did not advance generation")
	}
	if err := competitor.ReleaseReconciliationFence(ctx, *successor); err != nil {
		t.Fatal(err)
	}
}
