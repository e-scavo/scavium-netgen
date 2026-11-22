package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"testing"
	"time"
)

// Iter1702: independently valid request and transaction timestamps can
// still be mutually impossible. Terminal writes must reject a transaction
// created before its request, atomically, for all four terminal entrypoints.
func TestTerminal1702RejectsTransactionPredatingClaim(t *testing.T) {
	for _, route := range []string{"observed_confirm", "observed_fail", "legacy_confirm", "legacy_fail"} {
		t.Run(route, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			const id = "terminal-1702"
			makeSentClaim624(t, s, id)
			var claimCreated, hash string
			if err := s.db.QueryRow(`SELECT created_at FROM requests WHERE id=?`, id).Scan(&claimCreated); err != nil {
				t.Fatal(err)
			}
			created, err := parseTime(claimCreated)
			if err != nil {
				t.Fatal(err)
			}
			prior := formatTime(created.Add(-time.Hour))
			if _, err := s.db.Exec(`UPDATE transactions SET created_at=?, updated_at=? WHERE request_id=?`, prior, prior, id); err != nil {
				t.Fatal(err)
			}
			if err := s.db.QueryRow(`SELECT tx_hash FROM transactions WHERE request_id=?`, id).Scan(&hash); err != nil {
				t.Fatal(err)
			}
			switch route {
			case "observed_confirm":
				err = s.ConfirmObservedTransaction642(context.Background(), id, common.HexToHash(hash), 1, 1)
			case "observed_fail":
				err = s.FailObservedTransaction642(context.Background(), id, common.HexToHash(hash), "reverted")
			case "legacy_confirm":
				err = s.ConfirmTransaction(context.Background(), id, 1, 1)
			case "legacy_fail":
				err = s.FailTransaction(context.Background(), id, "reverted")
			}
			if err == nil {
				t.Fatal("accepted transaction predating its claim")
			}
			var claimStatus, txStatus string
			if err := s.db.QueryRow(`SELECT status FROM requests WHERE id=?`, id).Scan(&claimStatus); err != nil {
				t.Fatal(err)
			}
			if err := s.db.QueryRow(`SELECT status FROM transactions WHERE request_id=?`, id).Scan(&txStatus); err != nil {
				t.Fatal(err)
			}
			if claimStatus != "sent" || txStatus != "sent" {
				t.Fatalf("partial terminal transition: %s / %s", claimStatus, txStatus)
			}
		})
	}
}
