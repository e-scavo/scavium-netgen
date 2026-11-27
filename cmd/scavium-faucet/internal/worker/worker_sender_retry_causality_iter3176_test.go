package worker

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Impl26/3176: retry eligibility is a durable authorization boundary.
// An already-broadcast outcome is never automatically failed or requeued.
func TestWorker3176SenderTimestampCannotPredateRetryEligibility(t *testing.T) {
	base := time.Now().UTC().Add(-10 * time.Minute).Truncate(time.Second)
	for _, tc := range []struct {
		name                  string
		offset                time.Duration
		absentRetry, absentTx bool
		reject                bool
	}{
		{name: "one-nanosecond-before", offset: -time.Nanosecond, reject: true},
		{name: "exact-retry", offset: 0},
		{name: "one-nanosecond-after", offset: time.Nanosecond},
		{name: "legacy-retry-absent", offset: -time.Second, absentRetry: true},
		{name: "legacy-tx-time-absent", absentTx: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			claim := fakeClaim("retry-causality-3176")
			claim.CreatedAt = base.Add(-time.Minute)
			claim.UpdatedAt = base.Add(-time.Second)
			if !tc.absentRetry {
				retry := base
				claim.NextAttemptAt = &retry
			}
			tx := domain.Transaction{Hash: common.HexToHash("0x3176")}
			if !tc.absentTx {
				tx.CreatedAt = base.Add(tc.offset)
				tx.UpdatedAt = tx.CreatedAt
			}
			q := &fakeQueue{claims: []domain.Claim{claim}}
			sender := &evidenceSender2557{result: tx}
			err := New(q, sender, DefaultConfig(), nil).processBatch(context.Background())
			if tc.reject {
				if err == nil || !strings.Contains(err.Error(), "predates durable retry eligibility") || len(q.acked) != 0 || len(q.failed) != 0 {
					t.Fatalf("unsafe transition: err=%v ack=%v fail=%v", err, q.acked, q.failed)
				}
			} else if err != nil || len(q.acked) != 1 || len(q.failed) != 0 {
				t.Fatalf("expected ACK: err=%v ack=%v fail=%v", err, q.acked, q.failed)
			}
			if sender.calls != 1 {
				t.Fatalf("send calls=%d", sender.calls)
			}
		})
	}
}

// Impl26/3177: retry timestamps must compare absolute instants, not their
// timezone presentation. Reject a genuine earlier broadcast, not an offset.
func TestWorker3177RetryEligibilityTimezoneAndMixedCausality(t *testing.T) {
	base := time.Now().UTC().Add(-12 * time.Minute).Truncate(time.Second)
	west := time.FixedZone("west", -3*3600)
	east := time.FixedZone("east", 5*3600)
	for _, tc := range []struct {
		name   string
		offset time.Duration
		reject bool
	}{
		{"same-instant-different-zone", 0, false},
		{"earlier-instant", -time.Nanosecond, true},
		{"later-instant", time.Nanosecond, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			claim := fakeClaim("retry-zone-3177")
			claim.CreatedAt = base.Add(-2 * time.Minute)
			claim.UpdatedAt = base.Add(-time.Minute)
			retry := base.In(west)
			claim.NextAttemptAt = &retry
			sent := base.Add(tc.offset).In(east)
			tx := domain.Transaction{Hash: common.HexToHash("0x3177"), CreatedAt: sent, UpdatedAt: sent}
			q := &fakeQueue{claims: []domain.Claim{claim}}
			err := New(q, &evidenceSender2557{result: tx}, DefaultConfig(), nil).processBatch(context.Background())
			if tc.reject {
				if err == nil || !strings.Contains(err.Error(), "predates durable retry eligibility") || len(q.acked) != 0 || len(q.failed) != 0 {
					t.Fatalf("unsafe: %v ack=%v fail=%v", err, q.acked, q.failed)
				}
			} else if err != nil || len(q.acked) != 1 {
				t.Fatalf("expected ACK: %v ack=%v", err, q.acked)
			}
		})
	}
}
