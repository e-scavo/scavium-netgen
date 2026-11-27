package worker

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Impl26/3150-3152: sender success is post-broadcast evidence, not proof that
// its timestamps describe the durable reservation. Never ACK contradictory
// evidence, and never Fail/requeue a potentially broadcast payout.
func TestWorker3150SenderSubmissionCannotPredateClaim(t *testing.T) {
	now := time.Now().UTC().Add(-time.Minute)
	for _, tc := range []struct {
		name         string
		claimCreated time.Time
		txCreated    time.Time
		wantReject   bool
	}{
		{"predates-claim", now, now.Add(-time.Nanosecond), true},
		{"same-instant", now, now, false},
		{"later-submission", now, now.Add(time.Nanosecond), false},
		{"legacy-claim-created-absent", time.Time{}, now.Add(-time.Hour), false},
		{"legacy-tx-timestamps-absent", now, time.Time{}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			claim := fakeClaim("causality3150")
			claim.CreatedAt = tc.claimCreated
			claim.UpdatedAt = tc.claimCreated
			tx := domain.Transaction{Hash: common.HexToHash("0x3150")}
			if !tc.txCreated.IsZero() {
				tx.CreatedAt = tc.txCreated
				tx.UpdatedAt = tc.txCreated
			}
			q := &fakeQueue{claims: []domain.Claim{claim}}
			sender := &evidenceSender2557{result: tx}
			err := New(q, sender, DefaultConfig(), nil).processBatch(context.Background())
			if tc.wantReject {
				if err == nil || !strings.Contains(err.Error(), "predates durable claim") {
					t.Fatalf("expected causal mismatch: %v", err)
				}
				if len(q.acked) != 0 || len(q.failed) != 0 {
					t.Fatalf("unsafe post-broadcast transition ack=%v fail=%v", q.acked, q.failed)
				}
			} else if err != nil || len(q.acked) != 1 || len(q.failed) != 0 {
				t.Fatalf("expected ACK, err=%v ack=%v fail=%v", err, q.acked, q.failed)
			}
			if sender.calls != 1 {
				t.Fatalf("sender calls=%d", sender.calls)
			}
		})
	}
}

// Impl26/3152: compare instants, not timestamp strings or timezone labels.
// Two timestamps that print differently can still represent the same instant.
func TestWorker3152SenderCausalityTimezoneEquivalence(t *testing.T) {
	instant := time.Now().UTC().Add(-2 * time.Minute).Truncate(time.Second)
	zone := time.FixedZone("west", -3*3600)
	for _, tc := range []struct {
		name   string
		delta  time.Duration
		reject bool
	}{
		{"equal-in-different-zone", 0, false},
		{"one-nanosecond-earlier", -time.Nanosecond, true},
		{"one-nanosecond-later", time.Nanosecond, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			claim := fakeClaim("causality3152")
			claim.CreatedAt = instant.In(zone)
			claim.UpdatedAt = claim.CreatedAt
			timestamp := instant.Add(tc.delta)
			tx := domain.Transaction{Hash: common.HexToHash("0x3152"), CreatedAt: timestamp, UpdatedAt: timestamp}
			q := &fakeQueue{claims: []domain.Claim{claim}}
			err := New(q, &evidenceSender2557{result: tx}, DefaultConfig(), nil).processBatch(context.Background())
			if tc.reject {
				if err == nil || !strings.Contains(err.Error(), "predates durable claim") || len(q.acked) != 0 || len(q.failed) != 0 {
					t.Fatalf("unsafe rejection err=%v ack=%v fail=%v", err, q.acked, q.failed)
				}
			} else if err != nil || len(q.acked) != 1 {
				t.Fatalf("expected ACK err=%v ack=%v", err, q.acked)
			}
		})
	}
}
