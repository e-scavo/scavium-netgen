package sqlite

import (
	"context"
	"errors"
	"testing"
)

// A canceled precommit inspection must not attempt an RPC lookup or write.
func TestReinspect732RejectsCanceledContext(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := s.reinspectSignedAttempt(ctx, nil, "any-claim", 2)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled reinspection returned %v", err)
	}
}

// An empty journal cannot be mistaken for a valid selected signed attempt.
func TestReinspect732RejectsMissingAttempt(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	_, err := s.reinspectSignedAttempt(context.Background(), nil, "absent-claim", 2)
	if err == nil {
		t.Fatal("missing journal attempt accepted")
	}
}
