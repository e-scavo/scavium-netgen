package sqlite

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"
)

// Iter2040: valid RFC3339 offsets are not canonical UTC evidence. Both legacy
// terminal paths must reject them before overwriting the original timestamps.
func TestTerminalCanonicalChronologyIter2040(t *testing.T) {
	for _, table := range []string{"requests", "transactions"} {
		for _, column := range []string{"created_at", "updated_at"} {
			for _, confirm := range []bool{true, false} {
				t.Run(fmt.Sprintf("%s_%s_confirm_%v", table, column, confirm), func(t *testing.T) {
					s, err := Open("file:terminal2040?mode=memory&cache=shared")
					if err != nil {
						t.Fatal(err)
					}
					defer s.Close()
					id := fmt.Sprintf("terminal-2040-%s-%s-%v", table, column, confirm)
					makeSentClaim624(t, s, id)
					var original string
					query := fmt.Sprintf("SELECT %s FROM %s WHERE %s=?", column, table, map[bool]string{true: "id", false: "request_id"}[table == "requests"])
					if err := s.db.QueryRow(query, id).Scan(&original); err != nil {
						t.Fatal(err)
					}
					parsed, err := parseTime(original)
					if err != nil {
						t.Fatal(err)
					}
					alternate := parsed.In(time.FixedZone("offset", 3600)).Format(time.RFC3339Nano)
					update := fmt.Sprintf("UPDATE %s SET %s=? WHERE %s=?", table, column, map[bool]string{true: "id", false: "request_id"}[table == "requests"])
					if _, err := s.db.Exec(update, alternate, id); err != nil {
						t.Fatal(err)
					}
					call := func() error {
						if confirm {
							return s.ConfirmTransaction(context.Background(), id, 10, 21000)
						}
						return s.FailTransaction(context.Background(), id, "reverted")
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
						t.Fatalf("repaired canonical evidence rejected: %v", err)
					}
				})
			}
		}
	}
}
