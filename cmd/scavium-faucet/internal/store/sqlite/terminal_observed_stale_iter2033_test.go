package sqlite

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// Iter2033: a delayed receipt for a terminal transaction cannot be replayed.
func TestObservedTerminalStaleReceiptIter2033(t *testing.T) {
	for _, action := range []string{"confirm", "revert"} {
		t.Run(action, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			id := "stale-observed-2033"
			makeSentClaim624(t, s, id)
			var hash string
			if err := s.db.QueryRow(`SELECT tx_hash FROM transactions WHERE request_id=?`, id).Scan(&hash); err != nil {
				t.Fatal(err)
			}
			observed := common.HexToHash(hash)
			if err := s.ConfirmObservedTransaction642(context.Background(), id, observed, 100, 21000); err != nil {
				t.Fatal(err)
			}
			var err error
			if action == "confirm" {
				err = s.ConfirmObservedTransaction642(context.Background(), id, observed, 101, 22000)
			} else {
				err = s.FailObservedTransaction642(context.Background(), id, observed, "late revert")
			}
			if !errors.Is(err, ErrNotFound) {
				t.Fatalf("stale callback must be ErrNotFound: %v", err)
			}
			var status string
			if err := s.db.QueryRow(`SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
				t.Fatal(err)
			}
			if status != "confirmed" {
				t.Fatalf("stale callback changed request: %s", status)
			}
		})
	}
}
