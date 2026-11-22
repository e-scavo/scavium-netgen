package sqlite

import (
	"context"
	"testing"
)

// Corruption on a later page must not be silently normalized by database/sql.
func TestWatcher1739RejectsOffPageStorageTypeCorruption(t *testing.T) {
	for _, tc := range []struct{ name, table, column, value string }{
		{"request-amount-blob", "requests", "amount_wei", "CAST(x'3130' AS BLOB)"},
		{"request-retries-blob", "requests", "retry_count", "CAST(x'31' AS BLOB)"},
		{"transaction-value-blob", "transactions", "value_wei", "CAST(x'3130' AS BLOB)"},
		{"transaction-decimals-blob", "transactions", "token_decimals", "CAST(x'3138' AS BLOB)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			makeSentClaim624(t, s, "first-1739")
			makeSentClaim624(t, s, "second-1739")
			_, err := s.db.Exec("UPDATE " + tc.table + " SET " + tc.column + "=" + tc.value + " WHERE " + map[string]string{"requests": "id", "transactions": "request_id"}[tc.table] + "='second-1739'")
			if err != nil {
				t.Fatal(err)
			}
			pending, err := s.ListPendingTransactions(context.Background(), 1)
			if err == nil || len(pending) != 0 {
				t.Fatalf("off-page storage corruption accepted: pending=%v err=%v", pending, err)
			}
		})
	}
}
