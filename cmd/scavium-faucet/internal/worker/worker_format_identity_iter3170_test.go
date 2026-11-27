package worker

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Format controls can change the displayed order of a durable identifier
// without changing its stored bytes. They are not safe payout/cleanup IDs.
func TestWorker3170FormatControlClaimIDsFailClosed(t *testing.T) {
	for _, tc := range []struct {
		name, id string
		valid    bool
	}{
		{"bidi-override", "claim-\u202e321", false},
		{"bidi-isolate", "claim-\u2066123", false},
		{"zero-width-joiner", "claim-\u200d123", false},
		{"unicode-letters", "reclamo-ñ-東京", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			claim := fakeClaim(tc.id)
			if got := validUnsentReservationAt3140(claim, time.Now()); got != tc.valid {
				t.Fatalf("valid=%v want=%v", got, tc.valid)
			}
			q := &fakeQueue{claims: []domain.Claim{claim}}
			sender := &evidenceSender2557{result: domain.Transaction{Hash: common.HexToHash("0x3170")}}
			err := New(q, sender, DefaultConfig(), nil).processBatch(context.Background())
			if !tc.valid {
				if err == nil || !strings.Contains(err.Error(), "unsafe reserved payout") || sender.calls != 0 || len(q.acked) != 0 || len(q.failed) != 0 {
					t.Fatalf("unsafe processing err=%v sends=%d ack=%v fail=%v", err, sender.calls, q.acked, q.failed)
				}
			} else if err != nil || sender.calls != 1 || len(q.acked) != 1 {
				t.Fatalf("valid processing err=%v sends=%d ack=%v", err, sender.calls, q.acked)
			}
		})
	}
}

// Malformed multi-reservation responses must never release a format-control
// identity, even if another independent reservation is well formed.
func TestWorker3171FormatControlCleanupProtection(t *testing.T) {
	invalid := fakeClaim("claim-\u202eunsafe")
	valid := fakeClaim("claim-safe")
	protected := signedReservationIDsAt3141([]domain.Claim{invalid, valid}, time.Now())
	if _, ok := protected[invalid.ID]; !ok {
		t.Fatal("format-control identity was not protected from release")
	}
	if _, ok := protected[valid.ID]; ok {
		t.Fatal("independent valid identity was unnecessarily protected")
	}
	// Conflicting copies of the same durable identity must remain protected.
	conflicting := valid
	conflicting.RetryCount++
	protected = signedReservationIDsAt3141([]domain.Claim{valid, conflicting}, time.Now())
	if _, ok := protected[valid.ID]; !ok {
		t.Fatal("conflicting durable identity was not protected")
	}
}
