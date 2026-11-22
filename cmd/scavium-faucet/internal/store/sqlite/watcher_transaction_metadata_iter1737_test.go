package sqlite

import (
	"context"
	"math/big"
	"testing"
)

func TestWatcher1737RejectsGlobalCorruptTransactionMetadata(t *testing.T) {
	for _, tc := range []struct {
		name, column string
		value        any
	}{
		{"negative", "value_wei", "-1"},
		{"noncanonical", "value_wei", "001"},
		{"noninteger", "value_wei", "not-a-number"},
		{"oversized", "value_wei", new(big.Int).Lsh(big.NewInt(1), 256).String()},
		{"negative-decimals", "token_decimals", -1},
		{"oversized-decimals", "token_decimals", 256},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			makeSentClaim624(t, s, "first-1737")
			makeSentClaim624(t, s, "second-1737")
			if _, err := s.db.Exec("UPDATE transactions SET "+tc.column+"=? WHERE request_id='second-1737'", tc.value); err != nil {
				t.Fatal(err)
			}
			pending, err := s.ListPendingTransactions(context.Background(), 1)
			if err == nil || len(pending) != 0 {
				t.Fatalf("corrupt off-page metadata accepted: pending=%v err=%v", pending, err)
			}
		})
	}
}
