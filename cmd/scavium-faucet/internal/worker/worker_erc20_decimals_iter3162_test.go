package worker

import (
	"context"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// An explicit ERC20 sender result with zero decimals is contradictory to a
// reserved 18-decimal payout; zero must not silently mean "field omitted".
// Hash-only legacy sender evidence remains compatible.
func TestWorker3162ExplicitERC20ZeroDecimalsCannotBypassReservation(t *testing.T) {
	for _, tc := range []struct {
		name     string
		explicit bool
		decimals int
		reject   bool
	}{
		{"explicit-zero-mismatch", true, 0, true},
		{"explicit-matching", true, 18, false},
		{"explicit-nonzero-mismatch", true, 6, true},
		{"legacy-hash-only", false, 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			claim := fakeClaim("erc20-decimals-3162")
			claim.TokenType = domain.TokenTypeERC20
			claim.TokenDecimals = 18
			claim.TokenAddress = common.HexToAddress("0x0000000000000000000000000000000000000018")
			tx := domain.Transaction{Hash: common.HexToHash("0x3162"), TokenDecimals: tc.decimals}
			if tc.explicit {
				tx.TokenType = domain.TokenTypeERC20
				tx.TokenAddress = claim.TokenAddress
			}
			q := &fakeQueue{claims: []domain.Claim{claim}}
			sender := &evidenceSender2557{result: tx}
			err := New(q, sender, DefaultConfig(), nil).processBatch(context.Background())
			if tc.reject {
				if err == nil || !strings.Contains(err.Error(), "token decimals differ") || len(q.acked) != 0 || len(q.failed) != 0 {
					t.Fatalf("unsafe ACK/Fail err=%v ack=%v fail=%v", err, q.acked, q.failed)
				}
			} else if err != nil || len(q.acked) != 1 || len(q.failed) != 0 {
				t.Fatalf("expected ACK err=%v ack=%v fail=%v", err, q.acked, q.failed)
			}
			if sender.calls != 1 {
				t.Fatalf("sender calls=%d", sender.calls)
			}
		})
	}
}
