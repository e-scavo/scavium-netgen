package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"strings"
	"testing"
	"time"
)

// Iter1695: the receipt must not close a sent request whose immutable payout
// evidence was corrupted in SQLite after Ack.
func TestTerminal1695RejectsCorruptSentClaim(t *testing.T) {
	cases := []struct {
		name, column string
		value        any
	}{
		{"zero_amount", "amount_wei", "0"},
		{"noncanonical_amount", "amount_wei", "001"},
		{"negative_retries", "retry_count", -1},
		{"future_creation", "created_at", formatTime(time.Now().UTC().Add(time.Hour))},
		{"invalid_identity", "id", " terminal-1695 "},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			id := "terminal-1695"
			makeSentClaim624(t, s, id)
			// The invalid ID is changed in-place; the terminal caller uses the changed
			// ID to ensure that the row is actually selected and cannot be skipped.
			if _, err := s.db.Exec("UPDATE requests SET "+tc.column+"=? WHERE id=?", tc.value, id); err != nil {
				t.Fatal(err)
			}
			if tc.column == "id" {
				id = tc.value.(string)
			}
			err := s.ConfirmTransaction(context.Background(), id, 1, 1)
			if err == nil {
				t.Fatalf("accepted corrupt sent claim %s", tc.name)
			}
			var status string
			if e := s.db.QueryRow("SELECT status FROM requests WHERE id=?", id).Scan(&status); e != nil {
				t.Fatal(e)
			}
			if status != "sent" {
				t.Fatalf("corrupt request transitioned: %s", status)
			}
			if tc.column != "id" && strings.TrimSpace(id) == "" {
				t.Fatal("invalid test fixture")
			}
		})
	}
}

// Iter1696: all terminal APIs share the same transactional claim-integrity
// fence. A failed receipt is not permission to finalize corrupt payout data.
func TestTerminal1696AllRoutesRollbackOnCorruptAmount(t *testing.T) {
	for _, route := range []string{"observed_confirm", "observed_fail", "legacy_confirm", "legacy_fail"} {
		t.Run(route, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			id := "terminal-1696"
			makeSentClaim624(t, s, id)
			var hash string
			if err := s.db.QueryRow(`SELECT tx_hash FROM transactions WHERE request_id=?`, id).Scan(&hash); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.Exec(`UPDATE requests SET amount_wei='001' WHERE id=?`, id); err != nil {
				t.Fatal(err)
			}
			ctx := context.Background()
			var err error
			switch route {
			case "observed_confirm":
				err = s.ConfirmObservedTransaction642(ctx, id, common.HexToHash(hash), 1, 1)
			case "observed_fail":
				err = s.FailObservedTransaction642(ctx, id, common.HexToHash(hash), "reverted")
			case "legacy_confirm":
				err = s.ConfirmTransaction(ctx, id, 1, 1)
			case "legacy_fail":
				err = s.FailTransaction(ctx, id, "reverted")
			}
			if err == nil {
				t.Fatal("accepted noncanonical amount")
			}
			var claimStatus, txStatus string
			if err := s.db.QueryRow(`SELECT status FROM requests WHERE id=?`, id).Scan(&claimStatus); err != nil {
				t.Fatal(err)
			}
			if err := s.db.QueryRow(`SELECT status FROM transactions WHERE request_id=?`, id).Scan(&txStatus); err != nil {
				t.Fatal(err)
			}
			if claimStatus != "sent" || txStatus != "sent" {
				t.Fatalf("non-atomic terminal mutation: %s %s", claimStatus, txStatus)
			}
		})
	}
}
