package sqlite

import (
	"context"
	"fmt"
	"github.com/ethereum/go-ethereum/common"
	"strings"
	"testing"
	"time"
)

// Iter2041: the receipt-bound path shares the chronology fence with the
// legacy path, including rollback after noncanonical persisted timestamps.
func TestObservedCanonicalChronologyIter2041(t *testing.T) {
	for _, table := range []string{"requests", "transactions"} {
		for _, column := range []string{"created_at", "updated_at"} {
			for _, confirm := range []bool{true, false} {
				t.Run(fmt.Sprintf("%s_%s_confirm_%v", table, column, confirm), func(t *testing.T) {
					s, err := Open("file:terminal2041?mode=memory&cache=shared")
					if err != nil {
						t.Fatal(err)
					}
					defer s.Close()
					id := fmt.Sprintf("terminal-2041-%s-%s-%v", table, column, confirm)
					makeSentClaim624(t, s, id)
					var hash string
					if err := s.db.QueryRow("SELECT tx_hash FROM transactions WHERE request_id=?", id).Scan(&hash); err != nil {
						t.Fatal(err)
					}
					key := "request_id"
					if table == "requests" {
						key = "id"
					}
					var original string
					if err := s.db.QueryRow(fmt.Sprintf("SELECT %s FROM %s WHERE %s=?", column, table, key), id).Scan(&original); err != nil {
						t.Fatal(err)
					}
					parsed, err := parseTime(original)
					if err != nil {
						t.Fatal(err)
					}
					update := fmt.Sprintf("UPDATE %s SET %s=? WHERE %s=?", table, column, key)
					if _, err := s.db.Exec(update, parsed.In(time.FixedZone("offset", 3600)).Format(time.RFC3339Nano), id); err != nil {
						t.Fatal(err)
					}
					call := func() error {
						if confirm {
							return s.ConfirmObservedTransaction642(context.Background(), id, common.HexToHash(hash), 10, 21000)
						}
						return s.FailObservedTransaction642(context.Background(), id, common.HexToHash(hash), "reverted")
					}
					if err := call(); err == nil || !strings.Contains(err.Error(), "chronology") {
						t.Fatalf("noncanonical timestamp accepted: %v", err)
					}
					var status string
					if err := s.db.QueryRow("SELECT status FROM requests WHERE id=?", id).Scan(&status); err != nil {
						t.Fatal(err)
					}
					if status != "sent" {
						t.Fatalf("state mutated: %s", status)
					}
					if _, err := s.db.Exec(update, original, id); err != nil {
						t.Fatal(err)
					}
					if err := call(); err != nil {
						t.Fatalf("repaired evidence rejected: %v", err)
					}
				})
			}
		}
	}
}
