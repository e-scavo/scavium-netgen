package sqlite

import (
	"context"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// Iter2155: direct terminal entrypoints must not reuse one on-chain payment
// for two different claims, even when the second transaction hash differs
// only in hex case and the second claim is already terminal. Inventory is
// not a mandatory prerequisite for these public methods.
func TestTerminal2155RejectsCrossClaimReceiptReuse(t *testing.T) {
	for _, siblingStatus := range []string{"sent", "confirmed", "failed"} {
		for _, route := range []string{"observed-confirm", "observed-fail", "legacy-confirm", "legacy-fail"} {
			t.Run(siblingStatus+"/"+route, func(t *testing.T) {
				s := openTempStore(t)
				defer s.Close()
				makeSentClaim624(t, s, "claim-one-2155")
				makeSentClaim624(t, s, "claim-two-2155")
				var hash string
				if err := s.db.QueryRow(`SELECT tx_hash FROM transactions WHERE request_id=?`, "claim-one-2155").Scan(&hash); err != nil {
					t.Fatal(err)
				}
				// Case-insensitive duplication is not necessarily prevented by a
				// case-sensitive SQLite UNIQUE constraint.
				if _, err := s.db.Exec(`UPDATE transactions SET tx_hash=? WHERE request_id=?`, "0x"+strings.ToUpper(hash[2:]), "claim-two-2155"); err != nil {
					t.Fatal(err)
				}
				if siblingStatus != "sent" {
					if _, e := s.db.Exec(`UPDATE transactions SET status=? WHERE request_id=?`, siblingStatus, "claim-two-2155"); e != nil {
						t.Fatal(e)
					}
					if _, e := s.db.Exec(`UPDATE requests SET status=? WHERE id=?`, siblingStatus, "claim-two-2155"); e != nil {
						t.Fatal(e)
					}
				}
				var err error
				switch route {
				case "observed-confirm":
					err = s.ConfirmObservedTransaction642(context.Background(), "claim-one-2155", common.HexToHash(hash), 10, 21000)
				case "observed-fail":
					err = s.FailObservedTransaction642(context.Background(), "claim-one-2155", common.HexToHash(hash), "reverted")
				case "legacy-confirm":
					err = s.ConfirmTransaction(context.Background(), "claim-one-2155", 10, 21000)
				case "legacy-fail":
					err = s.FailTransaction(context.Background(), "claim-one-2155", "reverted")
				}
				if err == nil {
					t.Fatal("one on-chain transaction settled multiple claims")
				}
				for _, id := range []string{"claim-one-2155", "claim-two-2155"} {
					var claimStatus, txStatus string
					if e := s.db.QueryRow(`SELECT status FROM requests WHERE id=?`, id).Scan(&claimStatus); e != nil {
						t.Fatal(e)
					}
					if e := s.db.QueryRow(`SELECT status FROM transactions WHERE request_id=?`, id).Scan(&txStatus); e != nil {
						t.Fatal(e)
					}
					expected := "sent"
					if id == "claim-two-2155" {
						expected = siblingStatus
					}
					if claimStatus != expected || txStatus != expected {
						t.Fatalf("partial terminal transition for %s: %s/%s", id, claimStatus, txStatus)
					}
				}
			})
		}
	}
}
