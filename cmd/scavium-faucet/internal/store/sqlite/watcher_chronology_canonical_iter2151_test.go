package sqlite

import (
	"context"
	"strings"
	"testing"
)

// Iter2151-2152: a sent timestamp that parses to the same instant but uses a
// noncanonical offset must fail closed at inventory time, not only after RPC
// when a terminal transition validates chronology. Include a second sent claim
// to prove the invariant applies beyond the requested LIMIT page.
func TestPendingChronology2151RejectsNoncanonicalTimestamps(t *testing.T) {
	for _, field := range []struct{ table, column string }{
		{"requests", "created_at"}, {"requests", "updated_at"},
		{"transactions", "created_at"}, {"transactions", "updated_at"},
	} {
		t.Run(field.table+"_"+field.column, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			makeSentClaim624(t, s, "first-2151")
			makeSentClaim624(t, s, "second-2151")
			var raw string
			query := "SELECT " + field.column + " FROM " + field.table + " WHERE "
			if field.table == "requests" {
				query += "id=?"
			} else {
				query += "request_id=?"
			}
			if err := s.db.QueryRow(query, "second-2151").Scan(&raw); err != nil {
				t.Fatal(err)
			}
			if !strings.HasSuffix(raw, "Z") {
				t.Fatalf("unexpected fixture timestamp %q", raw)
			}
			replacement := strings.TrimSuffix(raw, "Z") + "+00:00"
			update := "UPDATE " + field.table + " SET " + field.column + "=? WHERE "
			if field.table == "requests" {
				update += "id=?"
			} else {
				update += "request_id=?"
			}
			if _, err := s.db.Exec(update, replacement, "second-2151"); err != nil {
				t.Fatal(err)
			}
			pending, err := s.ListPendingTransactions(context.Background(), 1)
			if err == nil || len(pending) != 0 {
				t.Fatalf("noncanonical chronology escaped global inventory: %+v, %v", pending, err)
			}
		})
	}
}
