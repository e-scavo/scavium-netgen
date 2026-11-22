package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"testing"
	"time"
)

// Iter1699: a terminal write must not overwrite corrupt sent transaction chronology and
// thereby make a malformed record appear healthy. All four terminal paths
// must reject it without partially changing either persisted state.
func TestTerminal1699RejectsCorruptSentTransactionChronology(t *testing.T) {
	for _, tc := range []struct{ name, created, updated string }{
		{"future_update", "", formatTime(time.Now().UTC().Add(time.Hour))},
		{"inverted", formatTime(time.Now().UTC()), formatTime(time.Now().UTC().Add(-time.Hour))},
		{"invalid_update", "", "not-a-time"},
		{"invalid_creation", "not-a-time", ""},
	} {
		for _, route := range []string{"observed_confirm", "observed_fail", "legacy_confirm", "legacy_fail"} {
			t.Run(tc.name+"/"+route, func(t *testing.T) {
				s := openTempStore(t)
				defer s.Close()
				id := "terminal-1699"
				makeSentClaim624(t, s, id)
				if tc.created != "" {
					if _, err := s.db.Exec(`UPDATE transactions SET created_at=? WHERE request_id=?`, tc.created, id); err != nil {
						t.Fatal(err)
					}
				}
				if tc.updated != "" {
					if _, err := s.db.Exec(`UPDATE transactions SET updated_at=? WHERE request_id=?`, tc.updated, id); err != nil {
						t.Fatal(err)
					}
				}
				var hash string
				if err := s.db.QueryRow(`SELECT tx_hash FROM transactions WHERE request_id=?`, id).Scan(&hash); err != nil {
					t.Fatal(err)
				}
				var err error
				switch route {
				case "observed_confirm":
					err = s.ConfirmObservedTransaction642(context.Background(), id, common.HexToHash(hash), 1, 1)
				case "observed_fail":
					err = s.FailObservedTransaction642(context.Background(), id, common.HexToHash(hash), "reverted")
				case "legacy_confirm":
					err = s.ConfirmTransaction(context.Background(), id, 1, 1)
				case "legacy_fail":
					err = s.FailTransaction(context.Background(), id, "reverted")
				}
				if err == nil {
					t.Fatal("accepted invalid chronology")
				}
				var claimStatus, txStatus string
				if e := s.db.QueryRow(`SELECT status FROM requests WHERE id=?`, id).Scan(&claimStatus); e != nil {
					t.Fatal(e)
				}
				if e := s.db.QueryRow(`SELECT status FROM transactions WHERE request_id=?`, id).Scan(&txStatus); e != nil {
					t.Fatal(e)
				}
				if claimStatus != "sent" || txStatus != "sent" {
					t.Fatalf("partial transition: claim=%s tx=%s", claimStatus, txStatus)
				}
			})
		}
	}
}
