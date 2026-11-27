package worker

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Impl26/3173: separator and invalid-encoding identities must neither be
// broadcast nor automatically released, including malformed adapter batches.
func TestWorker3173UnsafeUnicodeIdentityCannotAuthorizePayout(t *testing.T) {
	for _, tc := range []struct {
		name, id string
		valid    bool
	}{
		{"line-separator", "claim-\u2028x", false},
		{"paragraph-separator", "claim-\u2029x", false},
		{"invalid-utf8", "claim-\xffx", false},
		{"ordinary-unicode", "claim-ñ-東京", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			claim := fakeClaim(tc.id)
			if got := validUnsentReservationAt3140(claim, time.Now()); got != tc.valid {
				t.Fatalf("valid=%v want=%v", got, tc.valid)
			}
			sender := &evidenceSender2557{result: domain.Transaction{Hash: common.HexToHash("0x3173")}}
			q := &fakeQueue{claims: []domain.Claim{claim}}
			err := New(q, sender, DefaultConfig(), nil).processBatch(context.Background())
			if !tc.valid {
				if err == nil || !strings.Contains(err.Error(), "unsafe reserved payout") || sender.calls != 0 || len(q.acked) != 0 || len(q.failed) != 0 {
					t.Fatalf("unsafe err=%v sends=%d ack=%v fail=%v", err, sender.calls, q.acked, q.failed)
				}
				good := fakeClaim("independent-valid-3173")
				protected := signedReservationIDsAt3141([]domain.Claim{claim, good}, time.Now())
				if _, ok := protected[claim.ID]; !ok {
					t.Fatal("unsafe identity was not protected from cleanup")
				}
				if _, ok := protected[good.ID]; ok {
					t.Fatal("independent valid identity was protected")
				}
			} else if err != nil || sender.calls != 1 || len(q.acked) != 1 {
				t.Fatalf("valid err=%v sends=%d ack=%v", err, sender.calls, q.acked)
			}
		})
	}
}
