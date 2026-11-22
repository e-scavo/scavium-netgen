package sqlite

import (
	"context"
	"testing"
	"time"
)

// Iter1705: watcher inventory must fail closed on corrupt sent chronology,
// even when terminal writes would eventually reject the same record.
func TestWatcher1705RejectsFutureSentChronology(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	makeSentClaim624(t, s, "future-1705")
	future := formatTime(time.Now().UTC().Add(24 * time.Hour))
	if _, err := s.db.Exec(`UPDATE requests SET updated_at=? WHERE id=?`, future, "future-1705"); err != nil {
		t.Fatal(err)
	}
	if page, err := s.ListPendingTransactions(context.Background(), 1); err == nil || len(page) != 0 {
		t.Fatalf("future sent chronology accepted: page=%v err=%v", page, err)
	}
}

// Iter1706: inventory checks are global and atomic even when a corrupt
// record falls outside the selected page.
func TestWatcher1706GlobalSentChronology(t *testing.T) {
	for _, scenario := range []string{"request-future-created", "transaction-future-updated", "transaction-before-request", "request-inverted", "transaction-invalid"} {
		t.Run(scenario, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			makeSentClaim624(t, s, "healthy-1706")
			makeSentClaim624(t, s, "corrupt-1706")
			future := formatTime(time.Now().UTC().Add(24 * time.Hour))
			past := formatTime(time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC))
			var query, value string
			switch scenario {
			case "request-future-created":
				query = `UPDATE requests SET created_at=? WHERE id='corrupt-1706'`
				value = future
			case "transaction-future-updated":
				query = `UPDATE transactions SET updated_at=? WHERE request_id='corrupt-1706'`
				value = future
			case "transaction-before-request":
				query = `UPDATE transactions SET created_at=? WHERE request_id='corrupt-1706'`
				value = past
			case "request-inverted":
				query = `UPDATE requests SET updated_at=? WHERE id='corrupt-1706'`
				value = past
			case "transaction-invalid":
				query = `UPDATE transactions SET updated_at=? WHERE request_id='corrupt-1706'`
				value = "not-a-time"
			}
			if _, err := s.db.Exec(query, value); err != nil {
				t.Fatal(err)
			}
			if page, err := s.ListPendingTransactions(context.Background(), 1); err == nil || len(page) != 0 {
				t.Fatalf("corrupt global chronology accepted: page=%v err=%v", page, err)
			}
		})
	}
}
