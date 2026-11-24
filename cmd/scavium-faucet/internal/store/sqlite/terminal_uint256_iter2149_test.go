package sqlite

import (
	"context"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// Iter2149: the watcher inventory validates uint256 payout amounts, but direct
// terminal entrypoints can bypass that inventory (recovery tools and legacy
// adapters). A corrupted sent amount of 2^256 must never be finalized by any
// terminal route. Both request and transaction updates must roll back.
func TestTerminal2149RejectsOversizedPayoutAcrossRoutes(t *testing.T) {
	amount := new(big.Int).Lsh(big.NewInt(1), 256).String()
	for _, route := range []string{"observed-confirm", "observed-fail", "legacy-confirm", "legacy-fail"} {
		t.Run(route, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			id := "oversized-terminal-2149"
			makeSentClaim624(t, s, id)
			var hash string
			if err := s.db.QueryRow(`SELECT tx_hash FROM transactions WHERE request_id=?`, id).Scan(&hash); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.Exec(`UPDATE requests SET amount_wei=? WHERE id=?`, amount, id); err != nil {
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
			if err == nil {
				t.Fatal("terminal transition accepted an amount outside EVM uint256")
			}
			var claimStatus, txStatus string
			if err := s.db.QueryRow(`SELECT status FROM requests WHERE id=?`, id).Scan(&claimStatus); err != nil {
				t.Fatal(err)
			}
			if err := s.db.QueryRow(`SELECT status FROM transactions WHERE request_id=?`, id).Scan(&txStatus); err != nil {
				t.Fatal(err)
			}
			if claimStatus != "sent" || txStatus != "sent" {
				t.Fatalf("partial terminal transition: claim=%s tx=%s", claimStatus, txStatus)
			}
		})
	}
}
