package sqlite

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iterations 661-663: a journal that has a valid-looking hash and metadata
// but invalid raw signature must fail closed, even when hidden beyond LIMIT.
func TestWatcher663RejectsCorruptSignedBytesAfterRestart(t *testing.T) {
	for _, tc := range []struct {
		name   string
		column string
		value  any
	}{
		{"raw bytes", "signed_tx", []byte{0x01}},
		{"nonce mismatch", "nonce", int64(99)},
		{"chain mismatch", "chain_id", int64(1)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "payload.db")
			s, err := Open(path)
			if err != nil {
				t.Fatal(err)
			}
			makeSentClaim624(t, s, "healthy-663")
			hash, signed, sender := signedFixture93(t, 7)
			makeSentClaim624(t, s, "bad-663")
			if _, err = s.db.Exec(`UPDATE transactions SET tx_hash=? WHERE request_id='bad-663'`, hash.Hex()); err != nil {
				t.Fatal(err)
			}
			if _, err = s.db.Exec(`INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES(?,?,?,?,?,31337,'2026-01-01T00:00:00Z','2026-01-01T00:00:01Z')`, "bad-663", hash.Hex(), signed, 7, sender.Hex()); err != nil {
				t.Fatal(err)
			}
			if _, err = s.db.Exec(`UPDATE signed_transaction_attempts SET `+tc.column+`=? WHERE claim_id='bad-663'`, tc.value); err != nil {
				t.Fatal(err)
			}
			if err = s.Close(); err != nil {
				t.Fatal(err)
			}
			s, err = Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			if page, e := s.ListPendingTransactions(context.Background(), 1); e == nil || len(page) != 0 {
				t.Fatalf("invalid signed evidence accepted: %v %v", page, e)
			}
			for _, action := range []string{"observed-confirm", "observed-revert", "legacy-confirm", "legacy-revert"} {
				switch action {
				case "observed-confirm":
					err = s.ConfirmObservedTransaction642(context.Background(), "bad-663", hash, 100, 21000)
				case "observed-revert":
					err = s.FailObservedTransaction642(context.Background(), "bad-663", hash, "reverted")
				case "legacy-confirm":
					err = s.ConfirmTransaction(context.Background(), "bad-663", 100, 21000)
				case "legacy-revert":
					err = s.FailTransaction(context.Background(), "bad-663", "reverted")
				}
				if err == nil || !strings.Contains(err.Error(), "signed") {
					t.Fatalf("%s accepted invalid signed evidence: %v", action, err)
				}
				var status string
				if e := s.db.QueryRow(`SELECT status FROM requests WHERE id='bad-663'`).Scan(&status); e != nil {
					t.Fatal(e)
				}
				if status != string(domain.ClaimStatusSent) {
					t.Fatalf("%s changed status: %s", action, status)
				}
			}
		})
	}
}

func TestWatcher663ValidSignedJournalCanBeConfirmed(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	hash, signed, sender := signedFixture93(t, 7)
	makeSentClaim624(t, s, "valid-663")
	if _, err := s.db.Exec(`UPDATE transactions SET tx_hash=? WHERE request_id='valid-663'`, hash.Hex()); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES(?,?,?,?,?,31337,'2026-01-01T00:00:00Z',NULL)`, "valid-663", hash.Hex(), signed, 7, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ListPendingTransactions(context.Background(), 10); err == nil {
		t.Fatal("unresolved signed journal exposed to legacy watcher")
	}
	if _, err := s.db.Exec(`UPDATE signed_transaction_attempts SET resolved_at=? WHERE claim_id=?`, "2026-01-01T00:00:01Z", "valid-663"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ListPendingTransactions(context.Background(), 10); err != nil {
		t.Fatalf("resolved signed evidence rejected: %v", err)
	}
	if err := s.ConfirmObservedTransaction642(context.Background(), "valid-663", hash, 100, 21000); err != nil {
		t.Fatalf("valid signed receipt rejected: %v", err)
	}
}
