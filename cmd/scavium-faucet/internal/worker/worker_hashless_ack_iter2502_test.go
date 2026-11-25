package worker

import (
	"context"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

type hashlessSuccess2502 struct{}

func (hashlessSuccess2502) Send(context.Context, domain.Claim) (domain.Transaction, error) {
	return domain.Transaction{}, nil
}

// A success without a hash must never become a durable ACK even in the
// compatibility worker configuration without confirmed recovery.
func TestWorker2502HashlessSuccessNeverAcknowledgedInCompatibilityMode(t *testing.T) {
	q := &fakeQueue{claims: []domain.Claim{fakeClaim("hashless2502")}}
	w := New(q, hashlessSuccess2502{}, DefaultConfig(), nil)
	err := w.processBatch(context.Background())
	if err == nil || !strings.Contains(err.Error(), "without a transaction hash") {
		t.Fatalf("expected fail-closed missing hash, got %v", err)
	}
	if len(q.acked) != 0 || len(q.failed) != 0 {
		t.Fatalf("hashless success mutated payout: acked=%v failed=%v", q.acked, q.failed)
	}
}
