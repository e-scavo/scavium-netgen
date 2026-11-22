package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"
)

func TestStuck1750RejectsOffPageUint256Overflow(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	makeSentClaim624(t, s, "first-1750")
	makeSentClaim624(t, s, "second-1750")
	// Exercise the unsigned sending recovery path, not the sent watcher.
	if _, err := s.db.Exec("UPDATE requests SET status='sending' WHERE id IN ('first-1750','second-1750')"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec("DELETE FROM transactions WHERE request_id IN ('first-1750','second-1750')"); err != nil {
		t.Fatal(err)
	}
	tooLarge := new(big.Int).Lsh(big.NewInt(1), 256).String()
	if _, err := s.db.Exec("UPDATE requests SET amount_wei=? WHERE id='second-1750'", tooLarge); err != nil {
		t.Fatal(err)
	}
	got, err := s.ListStuckSending(context.Background(), 0, 1)
	if err == nil || len(got) != 0 {
		t.Fatalf("off-page overflow accepted: got=%v err=%v", got, err)
	}
}

func TestStuck1751RejectsOffPageStorageClasses(t *testing.T) {
	for _, tc := range []struct{ name, column, value string }{
		{"blob-amount", "amount_wei", "CAST(x'31' AS BLOB)"},
		{"blob-retry", "retry_count", "CAST(x'31' AS BLOB)"},
		{"blob-decimals", "token_decimals", "CAST(x'31' AS BLOB)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			makeSentClaim624(t, s, "first-1751")
			makeSentClaim624(t, s, "second-1751")
			if _, err := s.db.Exec("DELETE FROM transactions WHERE request_id IN ('first-1751','second-1751')"); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.Exec("UPDATE requests SET status='sending' WHERE id IN ('first-1751','second-1751')"); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.Exec("UPDATE requests SET " + tc.column + "=" + tc.value + " WHERE id='second-1751'"); err != nil {
				t.Fatal(err)
			}
			got, err := s.ListStuckSending(context.Background(), time.Hour, 1)
			if err == nil || len(got) != 0 {
				t.Fatalf("off-page invalid storage accepted: got=%v err=%v", got, err)
			}
		})
	}
}
