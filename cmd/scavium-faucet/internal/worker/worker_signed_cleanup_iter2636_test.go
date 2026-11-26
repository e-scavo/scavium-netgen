package worker

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

type signedMalformedQueue2636 struct {
	fakeQueue
	claimsReturned []domain.Claim
	err            error
	released       []string
}

func (q *signedMalformedQueue2636) DequeueBatch(context.Context, int) ([]domain.Claim, error) {
	return q.claimsReturned, q.err
}
func (q *signedMalformedQueue2636) ReleaseUnsentClaim(_ context.Context, id string) error {
	q.released = append(q.released, id)
	return nil
}
func TestWorker2636NeverReleasesSignedMalformedReservation(t *testing.T) {
	signed := fakeClaim("signed2636")
	signed.Transaction = &domain.Transaction{Hash: common.HexToHash("0x2636")}
	for _, tc := range []struct {
		name   string
		claims []domain.Claim
		err    error
	}{
		{"reservation_error", []domain.Claim{signed}, errors.New("adapter error")},
		{"oversized_batch", []domain.Claim{signed, fakeClaim("other2636")}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q := &signedMalformedQueue2636{claimsReturned: tc.claims, err: tc.err}
			s := &fakeSender{}
			w := New(q, s, DefaultConfig(), nil)
			err := w.processBatch(context.Background())
			if err == nil || !strings.Contains(err.Error(), "transaction evidence") {
				t.Fatalf("expected reconciliation fence, got %v", err)
			}
			for _, id := range q.released {
				if id == signed.ID {
					t.Fatalf("released signed reservation: %v", q.released)
				}
			}
			if s.calls != 0 || len(q.acked) != 0 {
				t.Fatalf("unexpected broadcast/ack: sends=%d ack=%v", s.calls, q.acked)
			}
		})
	}
}

// Iter2637: cancellation after the adapter has persisted a reservation must
// not release a claim carrying signed/broadcast evidence, even if its ID is valid.
type cancelSignedQueue2637 struct {
	signedMalformedQueue2636
	cancel context.CancelFunc
}

func (q *cancelSignedQueue2637) DequeueBatch(_ context.Context, _ int) ([]domain.Claim, error) {
	q.cancel()
	return q.claimsReturned, nil
}
func TestWorker2637CanceledReservationPreservesSignedEvidence(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	claim := fakeClaim("signed-cancel-2637")
	claim.Transaction = &domain.Transaction{Hash: common.HexToHash("0x2637")}
	q := &cancelSignedQueue2637{signedMalformedQueue2636: signedMalformedQueue2636{claimsReturned: []domain.Claim{claim}}, cancel: cancel}
	sender := &fakeSender{}
	err := New(q, sender, DefaultConfig(), nil).processBatch(ctx)
	if !errors.Is(err, context.Canceled) || !strings.Contains(err.Error(), "transaction evidence") {
		t.Fatalf("expected cancellation and reconciliation: %v", err)
	}
	if len(q.released) != 0 || sender.calls != 0 {
		t.Fatalf("unsafe release/send: %v %d", q.released, sender.calls)
	}
}

// Iter2638-2639: a malformed adapter can return stale and signed snapshots of
// the same reservation. The signed evidence must protect the ID even when the
// stale copy appears first; a distinct genuinely unsent lease remains releasable.
func TestWorker2638ConflictingReservationSnapshotsNeverReleaseSignedID(t *testing.T) {
	unsigned := fakeClaim("conflict2638")
	signed := unsigned
	signed.Transaction = &domain.Transaction{Hash: common.HexToHash("0x2638")}
	other := fakeClaim("unsent2638")
	for _, tc := range []struct {
		name   string
		claims []domain.Claim
		err    error
	}{
		{"error_unsigned_first", []domain.Claim{unsigned, signed, other}, errors.New("adapter error")},
		{"error_signed_first", []domain.Claim{signed, unsigned, other}, errors.New("adapter error")},
		{"oversized_unsigned_first", []domain.Claim{unsigned, signed, other}, nil},
		{"oversized_signed_first", []domain.Claim{signed, unsigned, other}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q := &signedMalformedQueue2636{claimsReturned: tc.claims, err: tc.err}
			sender := &fakeSender{}
			err := New(q, sender, DefaultConfig(), nil).processBatch(context.Background())
			if err == nil || !strings.Contains(err.Error(), "reconciliation required") {
				t.Fatalf("expected reconciliation error, got %v", err)
			}
			if len(q.released) != 1 || q.released[0] != other.ID {
				t.Fatalf("released incorrect IDs: %v", q.released)
			}
			if sender.calls != 0 || len(q.acked) != 0 {
				t.Fatalf("unexpected send or ACK: %d %v", sender.calls, q.acked)
			}
		})
	}
}
