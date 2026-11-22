package sqlite

import (
	"context"
	"testing"
)

func TestWatcher1718RejectsCorruptSentIdentityAndRetries(t *testing.T) {
	for _, scenario := range []string{"negative-retries", "blank-id", "spaced-id"} {
		t.Run(scenario, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			makeSentClaim624(t, s, "healthy-1718")
			makeSentClaim624(t, s, "corrupt-1718")
			var err error
			switch scenario {
			case "negative-retries":
				_, err = s.db.Exec(`UPDATE requests SET retry_count=-1 WHERE id='corrupt-1718'`)
			case "blank-id":
				_, err = s.db.Exec(`UPDATE requests SET id='' WHERE id='corrupt-1718'`)
			case "spaced-id":
				_, err = s.db.Exec(`UPDATE requests SET id=' corrupt-1718 ' WHERE id='corrupt-1718'`)
			}
			if err != nil {
				t.Fatal(err)
			}
			if page, err := s.ListPendingTransactions(context.Background(), 1); err == nil || len(page) != 0 {
				t.Fatalf("corrupt sent identity/retries accepted: page=%v err=%v", page, err)
			}
		})
	}
}
