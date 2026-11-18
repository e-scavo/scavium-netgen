package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"
)

func TestActivationEvidence983NilContextFailsClosed(t *testing.T) {
	evidence := chain.AuthorityEvidence{VerifiedAt: time.Now()}
	if err := validateActivationEvidence(nil, evidence); err == nil {
		t.Fatal("nil context must fail closed without panic")
	}
}

func TestActivationEvidence983CancelledContextFailsClosed(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	evidence := chain.AuthorityEvidence{VerifiedAt: time.Now()}
	if err := validateActivationEvidence(ctx, evidence); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
}
