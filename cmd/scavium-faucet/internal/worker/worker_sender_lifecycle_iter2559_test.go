package worker

import (
	"context"
	"math"
	"math/big"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2559: a non-SQLite queue must not ACK contradictory post-broadcast
// lifecycle metadata, nor Fail the potentially broadcast reservation.
func TestWorker2559RejectsContradictorySenderLifecycleBeforeAck(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func(*domain.Transaction)
	}{
		{"failed", func(tx *domain.Transaction) { tx.Status = domain.ClaimStatusFailed }},
		{"confirmed", func(tx *domain.Transaction) { tx.Status = domain.ClaimStatusConfirmed }},
		{"negative-value", func(tx *domain.Transaction) { tx.ValueWei = big.NewInt(-1) }},
		{"overflow-value", func(tx *domain.Transaction) { tx.ValueWei = new(big.Int).Lsh(big.NewInt(1), 257) }},
		{"negative-decimals", func(tx *domain.Transaction) { tx.TokenDecimals = -1 }},
		{"overflow-decimals", func(tx *domain.Transaction) { tx.TokenDecimals = 256 }},
		{"overflow-block", func(tx *domain.Transaction) { tx.BlockNumber = math.MaxUint64 }},
		{"premature-block", func(tx *domain.Transaction) { tx.BlockNumber = 1 }},
		{"overflow-gas", func(tx *domain.Transaction) { tx.GasUsed = math.MaxUint64 }},
		{"premature-gas", func(tx *domain.Transaction) { tx.GasUsed = 21000 }},
		{"created-only", func(tx *domain.Transaction) { tx.CreatedAt = time.Now().Add(-time.Second) }},
		{"updated-only", func(tx *domain.Transaction) { tx.UpdatedAt = time.Now().Add(-time.Second) }},
		{"reversed-timestamps", func(tx *domain.Transaction) {
			tx.CreatedAt = time.Now().Add(-time.Hour)
			tx.UpdatedAt = tx.CreatedAt.Add(-time.Second)
		}},
		{"future-created", func(tx *domain.Transaction) { tx.CreatedAt = time.Now().Add(time.Hour) }},
		{"future-updated", func(tx *domain.Transaction) { tx.UpdatedAt = time.Now().Add(time.Hour) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q := &fakeQueue{claims: []domain.Claim{fakeClaim("lifecycle2559")}}
			tx := domain.Transaction{Hash: common.HexToHash("0x2559")}
			tc.mutate(&tx)
			sender := &evidenceSender2557{result: tx}
			err := New(q, sender, DefaultConfig(), nil).processBatch(context.Background())
			if err == nil || !strings.Contains(err.Error(), "evidence mismatch") || sender.calls != 1 || len(q.acked) != 0 || len(q.failed) != 0 {
				t.Fatalf("err=%v sends=%d ack=%v fail=%v", err, sender.calls, q.acked, q.failed)
			}
		})
	}
}

// Iter2560: the lifecycle guard must not reject a correctly submitted
// transaction, including historical hash-only sender adapters.
func TestWorker2560AcceptsSentAndLegacyLifecycle(t *testing.T) {
	for _, status := range []domain.ClaimStatus{"", domain.ClaimStatusSent} {
		t.Run(string(status), func(t *testing.T) {
			now := time.Now().UTC().Add(-time.Second)
			tx := domain.Transaction{Hash: common.HexToHash("0x2560"), Status: status, CreatedAt: now, UpdatedAt: now, ValueWei: big.NewInt(1e18), BlockNumber: 0, GasUsed: 0}
			q := &fakeQueue{claims: []domain.Claim{fakeClaim("valid2560")}}
			sender := &evidenceSender2557{result: tx}
			if err := New(q, sender, DefaultConfig(), nil).processBatch(context.Background()); err != nil {
				t.Fatal(err)
			}
			if len(q.acked) != 1 || len(q.failed) != 0 {
				t.Fatalf("ack=%v fail=%v", q.acked, q.failed)
			}
		})
	}
}

func TestWorker2560ContradictorySenderStopsBeforeNextClaim(t *testing.T) {
	q := &fakeQueue{claims: []domain.Claim{fakeClaim("first2560"), fakeClaim("second2560")}}
	sender := &evidenceSender2557{result: domain.Transaction{Hash: common.HexToHash("0x2561"), Status: domain.ClaimStatusFailed}}
	err := New(q, sender, DefaultConfig(), nil).processBatch(context.Background())
	if err == nil || sender.calls != 1 || len(q.acked) != 0 || len(q.failed) != 0 || len(q.claims) != 1 {
		t.Fatalf("err=%v sends=%d ack=%v fail=%v remaining=%d", err, sender.calls, q.acked, q.failed, len(q.claims))
	}
}

// Iter2562: incomplete post-broadcast timestamps must stop the entire poll;
// neither the potentially sent claim nor the next queued claim may be retried.
func TestWorker2562IncompleteTimestampStopsBeforeNextSend(t *testing.T) {
	q := &fakeQueue{claims: []domain.Claim{fakeClaim("first2562"), fakeClaim("second2562")}}
	sender := &evidenceSender2557{result: domain.Transaction{
		Hash:      common.HexToHash("0x2562"),
		UpdatedAt: time.Now().UTC().Add(-time.Second),
	}}
	err := New(q, sender, DefaultConfig(), nil).processBatch(context.Background())
	if err == nil || !strings.Contains(err.Error(), "timestamps incomplete") {
		t.Fatalf("expected incomplete timestamp evidence: %v", err)
	}
	if sender.calls != 1 || len(q.acked) != 0 || len(q.failed) != 0 || len(q.claims) != 1 {
		t.Fatalf("sends=%d ack=%v fail=%v remaining=%d", sender.calls, q.acked, q.failed, len(q.claims))
	}
}
