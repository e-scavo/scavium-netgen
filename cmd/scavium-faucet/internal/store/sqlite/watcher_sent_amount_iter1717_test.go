package sqlite

import (
	"context"
	"testing"
)

// Iter1717: a watcher must reject corrupt payout amounts before RPC, including
// claims outside the requested page. Terminal checks alone are too late.
func TestWatcher1717RejectsGlobalCorruptSentAmounts(t *testing.T) {
	for _, raw := range []string{"0", "-1", "001", "+1", " 1", "not-a-number"} {
		t.Run(raw, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			makeSentClaim624(t, s, "healthy-1717")
			makeSentClaim624(t, s, "corrupt-1717")
			if _, err := s.db.Exec(`UPDATE requests SET amount_wei=? WHERE id='corrupt-1717'`, raw); err != nil {
				t.Fatal(err)
			}
			if page, err := s.ListPendingTransactions(context.Background(), 1); err == nil || len(page) != 0 {
				t.Fatalf("corrupt sent amount accepted: page=%v err=%v", page, err)
			}
		})
	}
}
