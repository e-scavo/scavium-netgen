package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"strings"
	"testing"
)

// Iter1692: a receipt hash must not bypass canonical persisted hash checks
// by taking the direct terminal API instead of ListPendingTransactions.
func TestTerminal1692RejectsMalformedPersistedHash(t *testing.T) {
	for _, bad := range []string{"0X" + strings.Repeat("a", 64), "0x" + strings.Repeat("0", 64), "0x" + strings.Repeat("z", 64)} {
		t.Run(bad[:4], func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			makeSentClaim624(t, s, "terminal-hash-1692")
			if _, err := s.db.Exec(`UPDATE transactions SET tx_hash=? WHERE request_id=?`, bad, "terminal-hash-1692"); err != nil {
				t.Fatal(err)
			}
			var err error
			if strings.HasPrefix(bad, "0X") {
				err = s.ConfirmObservedTransaction642(context.Background(), "terminal-hash-1692", common.HexToHash(bad), 1, 1)
			} else {
				err = s.ConfirmTransaction(context.Background(), "terminal-hash-1692", 1, 1)
			}
			if err == nil {
				t.Fatalf("terminal accepted noncanonical hash %q", bad)
			}
			var status string
			if e := s.db.QueryRow(`SELECT status FROM requests WHERE id=?`, "terminal-hash-1692").Scan(&status); e != nil {
				t.Fatal(e)
			}
			if status != "sent" {
				t.Fatalf("terminal mutated claim on corrupt hash: %s", status)
			}
		})
	}
}

// Iter1693: every terminal route, including failed receipts, must rollback
// the request update when persisted transaction evidence is corrupt.
func TestTerminal1693AllRoutesRejectCorruptHashAtomically(t *testing.T) {
	for _, route := range []string{"observed_confirm", "observed_fail", "legacy_confirm", "legacy_fail"} {
		t.Run(route, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			id := "terminal-hash-1693"
			makeSentClaim624(t, s, id)
			var original string
			if err := s.db.QueryRow(`SELECT tx_hash FROM transactions WHERE request_id=?`, id).Scan(&original); err != nil {
				t.Fatal(err)
			}
			bad := "0X" + original[2:]
			if _, err := s.db.Exec(`UPDATE transactions SET tx_hash=? WHERE request_id=?`, bad, id); err != nil {
				t.Fatal(err)
			}
			ctx := context.Background()
			var err error
			switch route {
			case "observed_confirm":
				err = s.ConfirmObservedTransaction642(ctx, id, common.HexToHash(original), 1, 1)
			case "observed_fail":
				err = s.FailObservedTransaction642(ctx, id, common.HexToHash(original), "reverted")
			case "legacy_confirm":
				err = s.ConfirmTransaction(ctx, id, 1, 1)
			case "legacy_fail":
				err = s.FailTransaction(ctx, id, "reverted")
			}
			if err == nil {
				t.Fatal("terminal accepted corrupt persisted hash")
			}
			var claimStatus, txStatus, txHash string
			if err := s.db.QueryRow(`SELECT status FROM requests WHERE id=?`, id).Scan(&claimStatus); err != nil {
				t.Fatal(err)
			}
			if err := s.db.QueryRow(`SELECT status,tx_hash FROM transactions WHERE request_id=?`, id).Scan(&txStatus, &txHash); err != nil {
				t.Fatal(err)
			}
			if claimStatus != "sent" || txStatus != "sent" || txHash != bad {
				t.Fatalf("non-atomic terminal rejection: request=%q transaction=%q hash=%q", claimStatus, txStatus, txHash)
			}
		})
	}
}
