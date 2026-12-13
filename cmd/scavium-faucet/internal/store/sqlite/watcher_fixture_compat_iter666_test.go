package sqlite

import (
	"context"
	"path/filepath"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Regression for the stricter 661/662 cryptographic fence: an authentic signed
// journal must still be accepted after a process restart. The old synthetic
// x'01' fixtures are not legitimate positive examples.
func TestWatcher666AuthenticSignedJournalSurvivesRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "authentic.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	makeSentClaim624(t, s, "authentic-666")
	hash, signed, sender := signedFixture93(t, 7)
	if _, err := s.db.Exec(`UPDATE transactions SET tx_hash=? WHERE request_id=?`, hash.Hex(), "authentic-666"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES(?,?,?,?,?,31337,'2026-01-01T00:00:00Z',NULL)`, "authentic-666", hash.Hex(), signed, 7, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`UPDATE signed_transaction_attempts SET resolved_at='2026-01-01T00:00:01Z' WHERE claim_id='authentic-666'`); err != nil {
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
	pending, err := s.ListPendingTransactions(context.Background(), 1)
	if err != nil || len(pending) != 1 || pending[0].TxHash != hash {
		t.Fatalf("valid signed journal not recovered: %v, %v", pending, err)
	}
	if err := s.ConfirmObservedTransaction642(context.Background(), "authentic-666", hash, 42, 21000); err != nil {
		t.Fatal(err)
	}
	var status string
	if err := s.db.QueryRow(`SELECT status FROM requests WHERE id=?`, "authentic-666").Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != string(domain.ClaimStatusConfirmed) {
		t.Fatalf("unexpected terminal status: %q", status)
	}
}
