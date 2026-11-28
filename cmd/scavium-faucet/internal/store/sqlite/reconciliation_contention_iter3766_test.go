package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"
)

// Iter3766: exercise both handles in every round rather than merely launching
// a competitor that could finish all its attempts before the first heartbeat.
// A held lease must yield the explicit already-held result, not a hidden BUSY.
func TestFence3766InterleavedRenewalsAndCompetingAcquisitions(t *testing.T) {
	path := testDatabasePath(t, "interleaved-3766.db")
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
	token, err := owner.AcquireReconciliationFence(ctx, "owner-3766", 15*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	for round := 0; round < 24; round++ {
		// Each round includes an independently completed competing acquisition
		// before the next renewal, so no attempt can be skipped by scheduling.
		result := make(chan error, 1)
		go func() {
			attempted, acquireErr := competitor.AcquireReconciliationFence(ctx, "competitor-3766", 15*time.Second)
			if acquireErr == nil {
				_ = competitor.ReleaseReconciliationFence(ctx, *attempted)
			}
			result <- acquireErr
		}()
		if acquireErr := <-result; acquireErr == nil || !strings.Contains(acquireErr.Error(), "already held") {
			t.Fatalf("round %d: expected held lease rejection, got %v", round, acquireErr)
		}
		renewed, renewErr := owner.RenewReconciliationFence(ctx, *token, 15*time.Second)
		if renewErr != nil {
			t.Fatalf("round %d: renew: %v", round, renewErr)
		}
		if renewed.Generation != token.Generation || !renewed.ExpiresAt.After(token.ExpiresAt) {
			t.Fatalf("round %d: invalid renewal continuity", round)
		}
		token = renewed
	}
	if err := owner.ReleaseReconciliationFence(ctx, *token); err != nil {
		t.Fatal(err)
	}
	successor, err := competitor.AcquireReconciliationFence(ctx, "competitor-3766", 15*time.Second)
	if err != nil {
		t.Fatalf("transfer: %v", err)
	}
	if successor.Generation != token.Generation+1 {
		t.Fatalf("transfer generation: got %d after %d", successor.Generation, token.Generation)
	}
	if err := competitor.ReleaseReconciliationFence(ctx, *successor); err != nil {
		t.Fatal(err)
	}
}
