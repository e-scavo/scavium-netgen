package sqlite

import (
	"context"
	"errors"
	"testing"
)

func TestRecordedRecovery811RejectsNilAndCanceledContexts(t *testing.T) {
	var absent *Store
	if err := absent.resolveRecordedConfirmedInspection322(context.Background(), nil, "claim", 3, ReconciliationFence{}, nil, 1); err == nil {
		t.Fatal("nil store accepted")
	}
	s := openTempStore(t)
	defer s.Close()
	if err := s.resolveRecordedConfirmedInspection322(nil, nil, "claim", 3, ReconciliationFence{}, nil, 1); err == nil {
		t.Fatal("nil context accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := s.resolveRecordedConfirmedInspection322(ctx, nil, "claim", 3, ReconciliationFence{}, nil, 1); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation lost: %v", err)
	}
}
