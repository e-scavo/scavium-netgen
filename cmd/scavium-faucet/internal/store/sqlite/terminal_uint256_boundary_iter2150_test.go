package sqlite

import (
	"context"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// Iter2150: a safety bound must be exact. The maximum uint256 payout remains
// representable, while 2^256 is rejected by the transactional terminal fence.
// Check both observed and legacy terminal routes to prevent a future fix from
// introducing an unintended lower amount ceiling or storage divergence.
func TestTerminal2150AcceptsMaximumUint256Amount(t *testing.T) {
	max := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1)).String()
	for _, route := range []string{"observed-confirm", "observed-fail", "legacy-confirm", "legacy-fail"} {
		t.Run(route, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			id := "max-uint256-terminal-2150"
			makeSentClaim624(t, s, id)
			var hash string
			if err := s.db.QueryRow(`SELECT tx_hash FROM transactions WHERE request_id=?`, id).Scan(&hash); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.Exec(`UPDATE requests SET amount_wei=? WHERE id=?`, max, id); err != nil {
				t.Fatal(err)
			}
			ctx := context.Background()
			var err error
			switch route {
			case "observed-confirm":
				err = s.ConfirmObservedTransaction642(ctx, id, common.HexToHash(hash), 10, 21000)
			case "observed-fail":
				err = s.FailObservedTransaction642(ctx, id, common.HexToHash(hash), "reverted")
			case "legacy-confirm":
				err = s.ConfirmTransaction(ctx, id, 10, 21000)
			case "legacy-fail":
				err = s.FailTransaction(ctx, id, "reverted")
			}
			if err != nil {
				t.Fatalf("maximum uint256 incorrectly rejected: %v", err)
			}
		})
	}
}
