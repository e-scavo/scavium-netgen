package sqlite

import (
	"context"
	"testing"
)

func TestWatcher1740RejectsOffPageInvalidChainCounters(t *testing.T) {
	for _, tc := range []struct{ name, column, value string }{
		{"negative-block", "block_number", "-1"},
		{"negative-gas", "gas_used", "-1"},
		{"blob-block", "block_number", "CAST(x'31' AS BLOB)"},
		{"blob-gas", "gas_used", "CAST(x'31' AS BLOB)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			makeSentClaim624(t, s, "first-1740")
			makeSentClaim624(t, s, "second-1740")
			if _, err := s.db.Exec("UPDATE transactions SET " + tc.column + "=" + tc.value + " WHERE request_id='second-1740'"); err != nil {
				t.Fatal(err)
			}
			pending, err := s.ListPendingTransactions(context.Background(), 1)
			if err == nil || len(pending) != 0 {
				t.Fatalf("off-page invalid chain counters accepted: pending=%v err=%v", pending, err)
			}
		})
	}
}
