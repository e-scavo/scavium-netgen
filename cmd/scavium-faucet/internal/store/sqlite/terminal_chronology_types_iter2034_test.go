package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"strings"
	"testing"
)

// Iter2034: SQLite silently converts BLOB timestamps to Go strings. Both
// receipt-bound terminal paths must reject this storage-class corruption.
func TestObservedTerminalRejectsBlobChronologyIter2034(t *testing.T) {
	for _, table := range []string{"requests", "transactions"} {
		for _, column := range []string{"created_at", "updated_at"} {
			for _, action := range []string{"confirm", "revert"} {
				t.Run(table+"/"+column+"/"+action, func(t *testing.T) {
					s := openTempStore(t)
					defer s.Close()
					id := "blob-chronology-2034"
					makeSentClaim624(t, s, id)
					predicate := "id=?"
					if table == "transactions" {
						predicate = "request_id=?"
					}
					var original string
					if err := s.db.QueryRow("SELECT "+column+" FROM "+table+" WHERE "+predicate, id).Scan(&original); err != nil {
						t.Fatal(err)
					}
					if _, err := s.db.Exec("UPDATE "+table+" SET "+column+"=CAST(? AS BLOB) WHERE "+predicate, original, id); err != nil {
						t.Fatal(err)
					}
					var hash string
					if err := s.db.QueryRow("SELECT tx_hash FROM transactions WHERE request_id=?", id).Scan(&hash); err != nil {
						t.Fatal(err)
					}
					call := func() error {
						if action == "confirm" {
							return s.ConfirmObservedTransaction642(context.Background(), id, common.HexToHash(hash), 100, 21000)
						}
						return s.FailObservedTransaction642(context.Background(), id, common.HexToHash(hash), "reverted")
					}
					if err := call(); err == nil || !strings.Contains(err.Error(), "chronology") {
						t.Fatalf("expected chronology rejection: %v", err)
					}
					var status string
					if err := s.db.QueryRow("SELECT status FROM requests WHERE id=?", id).Scan(&status); err != nil {
						t.Fatal(err)
					}
					if status != "sent" {
						t.Fatalf("request mutated: %s", status)
					}
					if _, err := s.db.Exec("UPDATE "+table+" SET "+column+"=? WHERE "+predicate, original, id); err != nil {
						t.Fatal(err)
					}
					if err := call(); err != nil {
						t.Fatalf("repaired chronology rejected: %v", err)
					}
				})
			}
		}
	}
}
