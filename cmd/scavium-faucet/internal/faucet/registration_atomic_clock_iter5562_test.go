package faucet

import (
	"context"
	"errors"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
)

func TestRegistration5562CancellationAtFinalProofClockPreservesChallenge(t *testing.T) {
	now := time.Now().UTC()
	svc := NewInMemoryReadServiceWithClock(config.Config{}, func() time.Time { return now })
	req, _ := registrationSigned5558(t, svc)
	sink := &registrationSink5558{}
	svc.SetTokenRegistrationSink(sink)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	calls := 0
	svc.now = func() time.Time {
		calls++
		// 1 registration timestamp; 2 preliminary proof check; 3 final proof
		// check; 4 confirmation timestamp. Cancellation at the last point
		// must not consume a proof or publish anything in the admin sink.
		if calls == 4 {
			cancel()
		}
		return now
	}
	if _, err := svc.SubmitTokenRegistration(ctx, req); !errors.Is(err, context.Canceled) {
		t.Fatalf("final clock canceled: %v (calls=%d)", err, calls)
	}
	if len(sink.committed) != 0 || svc.walletChallenges[req.WalletChallengeID].ConsumedAt != nil {
		t.Fatalf("uncommitted registration consumed proof: commits=%d", len(sink.committed))
	}
	svc.now = func() time.Time { return now }
	if _, err := svc.SubmitTokenRegistration(context.Background(), req); err != nil {
		t.Fatalf("signed retry: %v", err)
	}
	if len(sink.committed) != 1 {
		t.Fatalf("commits=%d", len(sink.committed))
	}
}
