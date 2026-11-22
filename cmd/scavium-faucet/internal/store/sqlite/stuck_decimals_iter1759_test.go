package sqlite

import (
	"context"
	"testing"
)

func TestStuck1759RejectsOffPageInvalidDecimals(t *testing.T) {
	for _, decimals := range []int{-1, 256} {
		s := openTempStore(t)
		makeSentClaim624(t, s, "valid1759")
		makeSentClaim624(t, s, "corrupt1759")
		if _, err := s.db.Exec("DELETE FROM transactions WHERE request_id IN ('valid1759','corrupt1759')"); err != nil {
			t.Fatal(err)
		}
		if _, err := s.db.Exec("UPDATE requests SET status='sending' WHERE id IN ('valid1759','corrupt1759')"); err != nil {
			t.Fatal(err)
		}
		if _, err := s.db.Exec("UPDATE requests SET token_decimals=? WHERE id='corrupt1759'", decimals); err != nil {
			t.Fatal(err)
		}
		got, err := s.ListStuckSending(context.Background(), 0, 1)
		if err == nil || len(got) != 0 {
			t.Fatalf("decimals=%d accepted got=%v err=%v", decimals, got, err)
		}
		s.Close()
	}
}
