package admin

import (
	"context"
	"errors"
	"testing"
)

func TestAdmin4005RuntimePolicyReadContext(t *testing.T) {
	s := NewInMemoryAdminService()
	if _, err := s.RuntimePolicy(nil); err == nil {
		t.Fatal("nil context accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := s.RuntimePolicy(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled read: %v", err)
	}
	if _, err := s.RuntimePolicy(context.Background()); err != nil {
		t.Fatalf("live read: %v", err)
	}
}
