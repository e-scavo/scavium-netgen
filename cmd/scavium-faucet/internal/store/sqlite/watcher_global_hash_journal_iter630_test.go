package sqlite

import (
	"context"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

func TestWatcher630RejectsCrossPageDuplicateHash(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	makeSentClaim624(t, s, "first-630")
	makeSentClaim624(t, s, "second-630")
	// The durable UNIQUE constraint now rejects the duplicate before the
	// watcher can encounter it. Assert the database boundary directly.
	var hash string
	if err := s.db.QueryRow(`SELECT tx_hash FROM transactions WHERE request_id='first-630'`).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`UPDATE transactions SET tx_hash=? WHERE request_id='second-630'`, hash); err == nil {
		t.Fatal("duplicate transaction hash accepted by durable constraint")
	}
}

func TestWatcher630RejectsCrossPageSignedJournalMismatch(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	makeSentClaim624(t, s, "first-630")
	makeSentClaim624(t, s, "second-630")
	if _, err := s.db.Exec(`UPDATE transactions SET tx_hash=? WHERE request_id='second-630'`, common.HexToHash("0x9988").Hex()); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`INSERT INTO signed_transaction_attempts (claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES (?,?,x'01',1,?,31337,'2026-01-01T00:00:00Z',NULL)`, "second-630", common.HexToHash("0x8877").Hex(), common.HexToAddress("0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266").Hex()); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`UPDATE signed_transaction_attempts SET resolved_at='2026-01-01T00:00:01Z' WHERE claim_id='second-630'`); err != nil {
		t.Fatal(err)
	}
	pending, err := s.ListPendingTransactions(context.Background(), 1)
	if err == nil || len(pending) != 0 || !strings.Contains(err.Error(), "second-630") {
		t.Fatalf("signed journal mismatch outside page accepted: pending=%v err=%v", pending, err)
	}
}

func TestWatcher630AcceptsMatchingSignedJournal(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	makeSentClaim624(t, s, "matching-630")
	hash, signed, sender := signedFixture93(t, 7)
	if _, err := s.db.Exec(`UPDATE transactions SET tx_hash=? WHERE request_id=?`, hash.Hex(), "matching-630"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`INSERT INTO signed_transaction_attempts (claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES (?,?,?,?,?,31337,'2026-01-01T00:00:00Z',NULL)`, "matching-630", hash.Hex(), signed, 7, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`UPDATE signed_transaction_attempts SET resolved_at='2026-01-01T00:00:01Z' WHERE claim_id='matching-630'`); err != nil {
		t.Fatal(err)
	}
	pending, err := s.ListPendingTransactions(context.Background(), 1)
	if err != nil || len(pending) != 1 {
		t.Fatalf("matching journal rejected: pending=%v err=%v", pending, err)
	}
}
