package sqlite

import (
	"context"
	"errors"
	"testing"
)

func TestAudit999RejectsNilAndCancelledContext(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	if result, err := s.AuditReconciliationObservations(nil, id, 10); err == nil || result != nil {
		t.Fatalf("nil context accepted: result=%+v err=%v", result, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if result, err := s.AuditReconciliationObservations(ctx, id, 10); !errors.Is(err, context.Canceled) || result != nil {
		t.Fatalf("cancelled context accepted: result=%+v err=%v", result, err)
	}
}

func TestExclusiveSnapshot1000RejectsNilAndCancelledContext(t *testing.T) {
	s, _ := setupSendingRPC235(t)
	defer s.Close()
	if err := s.validateExclusiveRecoverySnapshot336(nil, nil); err == nil {
		t.Fatal("nil context accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := s.validateExclusiveRecoverySnapshot336(ctx, nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled context accepted: %v", err)
	}
}
