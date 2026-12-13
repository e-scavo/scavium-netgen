package sqlite

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// These scenarios use a real on-disk SQLite database, closing and reopening
// the connection at every boundary rather than reusing an in-memory handle.
func TestWatcher636RestartInventoryFailClosed(t *testing.T) {
	for _, scenario := range []struct{ name, mutation string }{
		{"orphaned-sent-transaction", "UPDATE requests SET status='failed' WHERE id='second-636'"},
		{"missing-transaction", "DELETE FROM transactions WHERE request_id='second-636'"},
		{"corrupted-hash", "UPDATE transactions SET tx_hash='0x12' WHERE request_id='second-636'"},
		{"mismatched-journal", "UPDATE signed_transaction_attempts SET tx_hash='0x1234' WHERE claim_id='second-636'"},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "recovery.db")
			s, err := openFreshDurableTestStore6569_6(t, path)
			if err != nil {
				t.Fatal(err)
			}
			makeSentClaim624(t, s, "first-636")
			makeSentClaim624(t, s, "second-636")
			// Distinct valid hashes ensure each failure is caused by the targeted mutation.
			if _, err = s.db.Exec(`UPDATE transactions SET tx_hash=? WHERE request_id='first-636'`, common.HexToHash("0xf1").Hex()); err != nil {
				t.Fatal(err)
			}
			if scenario.name == "mismatched-journal" {
				_, err = s.db.Exec(`INSERT INTO signed_transaction_attempts (claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES (?,?,x'01',1,?,31337,'2026-01-01T00:00:00Z',NULL)`, "second-636", common.HexToHash("0xabc123").Hex(), common.HexToAddress("0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266").Hex())
				if err != nil {
					t.Fatal(err)
				}
			}
			if _, err = s.db.Exec(scenario.mutation); err != nil {
				// Immutable journal identity rejects the mismatched hash at write time.
				if scenario.name == "mismatched-journal" {
					return
				}
				t.Fatal(err)
			}
			if err = s.Close(); err != nil {
				t.Fatal(err)
			}
			for restart := 0; restart < 3; restart++ {
				s, err = Open(path)
				if err != nil {
					t.Fatal(err)
				}
				pending, err := s.ListPendingTransactions(context.Background(), 1)
				if err == nil || len(pending) != 0 {
					t.Fatalf("restart %d accepted inconsistent inventory: pending=%v err=%v", restart, pending, err)
				}
				if scenario.name == "orphaned-sent-transaction" && !strings.Contains(err.Error(), "no matching sent request") {
					t.Fatalf("wrong orphan error: %v", err)
				}
				if err = s.Close(); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}

func TestWatcher636RestartValidInventory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "valid.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	makeSentClaim624(t, s, "valid-636")
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	for restart := 0; restart < 3; restart++ {
		s, err = Open(path)
		if err != nil {
			t.Fatal(err)
		}
		pending, err := s.ListPendingTransactions(context.Background(), 1)
		if err != nil || len(pending) != 1 || pending[0].ClaimID != "valid-636" {
			t.Fatalf("restart %d: pending=%v err=%v", restart, pending, err)
		}
		if err = s.Close(); err != nil {
			t.Fatal(err)
		}
	}
}
