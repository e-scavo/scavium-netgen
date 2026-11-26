package worker

import (
	"context"
	"errors"
	"math/big"
	"strings"
	"sync"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
)

// Iter493: a generic sender error is not a safe-to-retry proof when the
// canonical preflight is configured for real payouts.
func TestWorker493ProductionGenericErrorRemainsSending(t *testing.T) {
	q := &fakeQueue{claims: []domain.Claim{fakeClaim("first-493"), fakeClaim("second-493")}}
	s := &senderWithEvidence489{err: errors.New("unexpected upstream response")}
	preflights := 0
	w := New(q, s, DefaultConfig(), nil).WithConfirmedRecovery422(func(context.Context) error {
		preflights++
		return nil
	})
	err := w.processBatch(context.Background())
	if err == nil || !strings.Contains(err.Error(), "reconciliation") {
		t.Fatalf("expected reconciliation stop, got %v", err)
	}
	if s.calls != 1 || len(q.failed) != 0 || len(q.acked) != 0 || len(q.claims) != 1 || preflights != 2 {
		t.Fatalf("unsafe production retry: calls=%d failed=%d acked=%d queued=%d preflights=%d", s.calls, len(q.failed), len(q.acked), len(q.claims), preflights)
	}
}

// Iter494: a success without a hash is acceptable only for dry-run workers;
// it cannot be recorded as a successful real blockchain payout.
func TestWorker494ProductionZeroHashSuccessRequiresReview(t *testing.T) {
	q := &fakeQueue{claims: []domain.Claim{fakeClaim("first-494"), fakeClaim("second-494")}}
	s := &senderWithEvidence489{tx: domain.Transaction{}}
	w := New(q, s, DefaultConfig(), nil).WithConfirmedRecovery422(func(context.Context) error { return nil })
	err := w.processBatch(context.Background())
	if err == nil || !strings.Contains(err.Error(), "without a transaction hash") {
		t.Fatalf("expected missing-hash stop, got %v", err)
	}
	if s.calls != 1 || len(q.failed) != 0 || len(q.acked) != 0 || len(q.claims) != 1 {
		t.Fatalf("unsafe hashless acknowledgement: calls=%d failed=%d acked=%d queued=%d", s.calls, len(q.failed), len(q.acked), len(q.claims))
	}
}

// Iter495: normal hash-bearing production sends still acknowledge; these
// checks must not disable healthy payouts or the preflight cadence.
func TestWorker495ProductionHashSuccessAcknowledges(t *testing.T) {
	q := &fakeQueue{claims: []domain.Claim{fakeClaim("first-495")}}
	s := &senderWithEvidence489{tx: domain.Transaction{Hash: common.HexToHash("0x1234")}}
	preflights := 0
	w := New(q, s, DefaultConfig(), nil).WithConfirmedRecovery422(func(context.Context) error { preflights++; return nil })
	if err := w.processBatch(context.Background()); err != nil {
		t.Fatalf("healthy production payout failed: %v", err)
	}
	if s.calls != 1 || len(q.acked) != 1 || len(q.failed) != 0 || preflights != 3 {
		t.Fatalf("unexpected successful payout: calls=%d acked=%d failed=%d preflights=%d", s.calls, len(q.acked), len(q.failed), preflights)
	}
}

// hashSender495 models the production sender contract in preflight tests.
// The historical fakeSender returns a zero hash, appropriate for dry-run only.
type hashSender495 struct {
	mu    sync.Mutex
	calls int
}

func (s *hashSender495) Send(_ context.Context, _ domain.Claim) (domain.Transaction, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls++
	return domain.Transaction{Hash: common.BigToHash(big.NewInt(int64(s.calls)))}, nil
}
