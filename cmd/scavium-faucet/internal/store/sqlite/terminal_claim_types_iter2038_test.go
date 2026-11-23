package sqlite

import (
	"context"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// Iter2038: terminal evidence must not silently coerce SQLite storage classes.
func TestTerminalRejectsClaimStorageClassIter2038(t *testing.T) {
	for _, column := range []string{"amount_wei", "retry_count"} {
		for _, action := range []string{"observed-confirm", "observed-revert", "legacy-confirm", "legacy-revert"} {
			t.Run(column+"/"+action, func(t *testing.T) {
				s := openTempStore(t)
				defer s.Close()
				id := "claim-type-2038"
				makeSentClaim624(t, s, id)
				var hash string
				if err := s.db.QueryRow("SELECT tx_hash FROM transactions WHERE request_id=?", id).Scan(&hash); err != nil {
					t.Fatal(err)
				}
				var original interface{}
				if err := s.db.QueryRow("SELECT "+column+" FROM requests WHERE id=?", id).Scan(&original); err != nil {
					t.Fatal(err)
				}
				if column == "amount_wei" {
					if _, err := s.db.Exec("UPDATE requests SET amount_wei=CAST(amount_wei AS BLOB) WHERE id=?", id); err != nil {
						t.Fatal(err)
					}
				} else {
					if _, err := s.db.Exec("UPDATE requests SET retry_count=CAST(retry_count AS BLOB) WHERE id=?", id); err != nil {
						t.Fatal(err)
					}
				}
				call := func() error {
					switch action {
					case "observed-confirm":
						return s.ConfirmObservedTransaction642(context.Background(), id, common.HexToHash(hash), 100, 21000)
					case "observed-revert":
						return s.FailObservedTransaction642(context.Background(), id, common.HexToHash(hash), "reverted")
					case "legacy-confirm":
						return s.ConfirmTransaction(context.Background(), id, 100, 21000)
					default:
						return s.FailTransaction(context.Background(), id, "reverted")
					}
				}
				if err := call(); err == nil || !strings.Contains(err.Error(), "terminal claim evidence") {
					t.Fatalf("expected claim evidence rejection: %v", err)
				}
				var status string
				if err := s.db.QueryRow("SELECT status FROM requests WHERE id=?", id).Scan(&status); err != nil {
					t.Fatal(err)
				}
				if status != "sent" {
					t.Fatalf("claim mutated: %s", status)
				}
				if _, err := s.db.Exec("UPDATE requests SET "+column+"=? WHERE id=?", original, id); err != nil {
					t.Fatal(err)
				}
				if err := call(); err != nil {
					t.Fatalf("repaired evidence rejected: %v", err)
				}
			})
		}
	}
}
