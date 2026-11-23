package sqlite

import (
	"context"
	"strings"
	"testing"
)

// Iter2035: legacy terminal entrypoints share the chronology validator and
// must not bypass its SQLite storage-class fence.
func TestLegacyTerminalRejectsBlobChronologyIter2035(t *testing.T) {
	for _, table := range []string{"requests", "transactions"} {
		for _, column := range []string{"created_at", "updated_at"} {
			for _, action := range []string{"confirm", "revert"} {
				t.Run(table+"/"+column+"/"+action, func(t *testing.T) {
					s := openTempStore(t)
					defer s.Close()
					id := "legacy-blob-2035"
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
					call := func() error {
						if action == "confirm" {
							return s.ConfirmTransaction(context.Background(), id, 100, 21000)
						}
						return s.FailTransaction(context.Background(), id, "reverted")
					}
					if err := call(); err == nil || !strings.Contains(err.Error(), "chronology") {
						t.Fatalf("expected chronology rejection: %v", err)
					}
					var status string
					if err := s.db.QueryRow("SELECT status FROM requests WHERE id=?", id).Scan(&status); err != nil {
						t.Fatal(err)
					}
					if status != "sent" {
						t.Fatalf("mutated request: %s", status)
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
