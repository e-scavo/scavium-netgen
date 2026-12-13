package sqlite

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
)

// The journal and transaction row are checked in the same write transaction
// as the terminal state transition, even if the watcher previously read a
// consistent (but now stale) inventory snapshot.
func TestWatcher639TerminalJournalMismatchRollsBack(t *testing.T) {
	for _, action := range []string{"confirm", "revert"} {
		t.Run(action, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "terminal.db")
			s, err := openFreshDurableTestStore6569_6(t, path)
			if err != nil {
				t.Fatal(err)
			}
			makeSentClaim624(t, s, "terminal-639")
			hash, signed, sender := signedFixture93(t, 7)
			if _, err := s.db.Exec(`UPDATE transactions SET tx_hash=? WHERE request_id='terminal-639'`, hash.Hex()); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.Exec(`INSERT INTO signed_transaction_attempts (claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES (?,?,?,?,?,31337,'2026-01-01T00:00:00Z',NULL)`, "terminal-639", hash.Hex(), signed, 7, sender.Hex()); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.Exec(`UPDATE signed_transaction_attempts SET resolved_at='2026-01-01T00:00:01Z' WHERE claim_id='terminal-639'`); err != nil {
				t.Fatal(err)
			}
			if _, err := s.ListPendingTransactions(context.Background(), 1); err != nil {
				t.Fatal(err)
			}
			// Change the persisted transaction after the watcher snapshot.
			if _, err := s.db.Exec(`UPDATE transactions SET tx_hash=? WHERE request_id='terminal-639'`, common.HexToHash("0xdeadbeef").Hex()); err != nil {
				t.Fatal(err)
			}
			if err := s.Close(); err != nil {
				t.Fatal(err)
			}
			s, err = Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			if action == "confirm" {
				err = s.ConfirmTransaction(context.Background(), "terminal-639", 99, 21000)
			} else {
				err = s.FailTransaction(context.Background(), "terminal-639", "reverted")
			}
			if err == nil || !strings.Contains(err.Error(), "journal mismatch") {
				t.Fatalf("expected journal mismatch: %v", err)
			}
			var requestStatus, transactionStatus string
			if err := s.db.QueryRow(`SELECT status FROM requests WHERE id='terminal-639'`).Scan(&requestStatus); err != nil {
				t.Fatal(err)
			}
			if err := s.db.QueryRow(`SELECT status FROM transactions WHERE request_id='terminal-639'`).Scan(&transactionStatus); err != nil {
				t.Fatal(err)
			}
			if requestStatus != string(domain.ClaimStatusSent) || transactionStatus != string(domain.ClaimStatusSent) {
				t.Fatalf("terminal state committed despite mismatch: %q / %q", requestStatus, transactionStatus)
			}
		})
	}
}

func TestWatcher639TerminalLegacyAndMatchingJournal(t *testing.T) {
	for _, withJournal := range []bool{false, true} {
		t.Run(map[bool]string{false: "legacy", true: "matching"}[withJournal], func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			makeSentClaim624(t, s, "valid-639")
			if withJournal {
				hash, signed, sender := signedFixture93(t, 7)
				if _, err := s.db.Exec(`UPDATE transactions SET tx_hash=? WHERE request_id=?`, hash.Hex(), "valid-639"); err != nil {
					t.Fatal(err)
				}
				if _, err := s.db.Exec(`INSERT INTO signed_transaction_attempts (claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES (?,?,?,?,?,31337,'2026-01-01T00:00:00Z',NULL)`, "valid-639", hash.Hex(), signed, 7, sender.Hex()); err != nil {
					t.Fatal(err)
				}
				if _, err := s.db.Exec(`UPDATE signed_transaction_attempts SET resolved_at='2026-01-01T00:00:01Z' WHERE claim_id='valid-639'`); err != nil {
					t.Fatal(err)
				}
			}
			if err := s.ConfirmTransaction(context.Background(), "valid-639", 99, 21000); err != nil {
				t.Fatal(err)
			}
		})
	}
}
