package sqlite

import (
	"context"
	"testing"
)

// The watcher must reject malformed off-page evidence before performing RPC.
// database/sql can coerce a BLOB to a string; checking parsed timestamps alone
// is therefore insufficient to prove that the SQLite row is canonical.
func TestWatcher1798RejectsOffPageChronologyStorageCorruption(t *testing.T) {
	for _, tc := range []struct{ name, table, column string }{
		{"request-created", "requests", "created_at"},
		{"request-updated", "requests", "updated_at"},
		{"transaction-created", "transactions", "created_at"},
		{"transaction-updated", "transactions", "updated_at"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			makeSentClaim624(t, s, "first-1798")
			makeSentClaim624(t, s, "second-1798")
			idColumn := "id"
			if tc.table == "transactions" {
				idColumn = "request_id"
			}
			query := "UPDATE " + tc.table + " SET " + tc.column + "=CAST(" + tc.column + " AS BLOB) WHERE " + idColumn + "='second-1798'"
			if _, err := s.db.Exec(query); err != nil {
				t.Fatal(err)
			}
			pending, err := s.ListPendingTransactions(context.Background(), 1)
			if err == nil || len(pending) != 0 {
				t.Fatalf("accepted off-page chronology corruption: %v %v", pending, err)
			}
		})
	}
}

func TestWatcher1799RejectsOffPageRequestDecimalsCorruption(t *testing.T) {
	for _, tc := range []struct{ name, value string }{
		{"negative", "-1"},
		{"overflow", "256"},
		{"blob", "CAST(x'3138' AS BLOB)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			makeSentClaim624(t, s, "first-1799")
			makeSentClaim624(t, s, "second-1799")
			if _, err := s.db.Exec("UPDATE requests SET token_decimals=" + tc.value + " WHERE id='second-1799'"); err != nil {
				t.Fatal(err)
			}
			pending, err := s.ListPendingTransactions(context.Background(), 1)
			if err == nil || len(pending) != 0 {
				t.Fatalf("accepted off-page request decimals corruption: %v %v", pending, err)
			}
		})
	}
}

// A canonical uint8 maximum remains valid; the hardening must not reject
// legitimate tokens while checking the entire sent inventory.
func TestWatcher1800AcceptsMaximumRequestDecimals(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	makeSentClaim624(t, s, "first-1800")
	makeSentClaim624(t, s, "second-1800")
	if _, err := s.db.Exec("UPDATE requests SET token_decimals=255 WHERE id='second-1800'"); err != nil {
		t.Fatal(err)
	}
	pending, err := s.ListPendingTransactions(context.Background(), 1)
	if err != nil || len(pending) != 1 {
		t.Fatalf("canonical max decimals rejected: %v %v", pending, err)
	}
}
