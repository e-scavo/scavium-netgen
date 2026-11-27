package worker

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Impl26/3155-3157: intake creation is not the last durable authorization.
// A sender response predating reservation's latest update is ambiguous after
// broadcast, even when it postdates claim creation. Do not ACK or requeue.
func TestWorker3155SenderSubmissionCannotPredateReservationUpdate(t *testing.T) {
	base := time.Now().UTC().Add(-5 * time.Minute).Truncate(time.Second)
	cases := []struct {
		name      string
		update    time.Time
		submitted time.Time
		reject    bool
	}{
		{"before-reservation-update", base.Add(2 * time.Minute), base.Add(time.Minute), true},
		{"one-nanosecond-before-update", base.Add(time.Minute), base.Add(time.Minute - time.Nanosecond), true},
		{"exact-update", base.Add(time.Minute), base.Add(time.Minute), false},
		{"after-update", base.Add(time.Minute), base.Add(time.Minute + time.Nanosecond), false},
		{"legacy-update-absent", time.Time{}, base.Add(time.Minute), false},
		{"legacy-transaction-time-absent", base.Add(time.Minute), time.Time{}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			claim := fakeClaim("reservation-causality-3155")
			claim.CreatedAt = base
			claim.UpdatedAt = tc.update
			tx := domain.Transaction{Hash: common.HexToHash("0x3155")}
			if !tc.submitted.IsZero() {
				tx.CreatedAt = tc.submitted
				tx.UpdatedAt = tc.submitted
			}
			queue := &fakeQueue{claims: []domain.Claim{claim}}
			sender := &evidenceSender2557{result: tx}
			err := New(queue, sender, DefaultConfig(), nil).processBatch(context.Background())
			if tc.reject {
				if err == nil || !strings.Contains(err.Error(), "predates durable reservation update") || len(queue.acked) != 0 || len(queue.failed) != 0 {
					t.Fatalf("unsafe transition: err=%v ack=%v fail=%v", err, queue.acked, queue.failed)
				}
			} else if err != nil || len(queue.acked) != 1 || len(queue.failed) != 0 {
				t.Fatalf("expected ack: err=%v ack=%v fail=%v", err, queue.acked, queue.failed)
			}
			if sender.calls != 1 {
				t.Fatalf("send calls=%d", sender.calls)
			}
		})
	}
}

// Impl26/3156: causal ordering uses instants, never timezone formatting.
// Claim creation can precede the transaction while the durable reservation
// update is later; only the latter must prevent an unsafe ACK.
func TestWorker3156ReservationUpdateTimezoneCausality(t *testing.T) {
	base := time.Now().UTC().Add(-10 * time.Minute).Truncate(time.Second)
	west := time.FixedZone("west", -3*3600)
	east := time.FixedZone("east", 5*3600)
	for _, tc := range []struct {
		name   string
		delta  time.Duration
		reject bool
	}{
		{"equal-in-different-zones", 0, false},
		{"earlier-than-update", -time.Nanosecond, true},
		{"later-than-update", time.Nanosecond, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			claim := fakeClaim("reservation-zone-3156")
			claim.CreatedAt = base.Add(-time.Minute)
			claim.UpdatedAt = base.In(west)
			sent := base.Add(tc.delta).In(east)
			tx := domain.Transaction{Hash: common.HexToHash("0x3156"), CreatedAt: sent, UpdatedAt: sent}
			queue := &fakeQueue{claims: []domain.Claim{claim}}
			err := New(queue, &evidenceSender2557{result: tx}, DefaultConfig(), nil).processBatch(context.Background())
			if tc.reject {
				if err == nil || !strings.Contains(err.Error(), "predates durable reservation update") || len(queue.acked) != 0 || len(queue.failed) != 0 {
					t.Fatalf("unsafe: %v ack=%v fail=%v", err, queue.acked, queue.failed)
				}
			} else if err != nil || len(queue.acked) != 1 {
				t.Fatalf("expected ack: %v ack=%v", err, queue.acked)
			}
		})
	}
}
