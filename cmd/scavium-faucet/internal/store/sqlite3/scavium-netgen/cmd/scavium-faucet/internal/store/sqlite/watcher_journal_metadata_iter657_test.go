package sqlite

import (
	"path/filepath"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// Iterations 655-657: a valid-looking hash does not make corrupted SQLite
// journal metadata safe to reconcile, even when hidden beyond LIMIT.
func TestWatcher657JournalMetadataFailClosedAcrossRestart(t *testing.T) {
	for _, tc := range []struct {
		name, column string
		value        any
	}{
		{"empty signed payload", "signed_tx", []byte{}},
		{"invalid nonce", "nonce", int64(-1)},
		{"invalid chain", "chain_id", int64(0)},
		{"invalid sender", "sender_address", "not-an-address"},
		{"invalid prepared timestamp storage", "prepared_at", []byte("2026-01-01T00:00:00Z")},
		{"invalid resolved timestamp storage", "resolved_at", []byte("2026-01-01T00:00:01Z")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "journal.db")
			s, err := openFreshDurableTestStore6569_6(t, path)
			if err != nil {
				t.Fatal(err)
			}
			makeSentClaim624(t, s, "first-657")
			if _, err = s.db.Exec(`UPDATE transactions SET tx_hash=? WHERE request_id='first-657'`, common.HexToHash("0x987654").Hex()); err != nil {
				t.Fatal(err)
			}
			makeSentClaim624(t, s, "second-657")
			hash := common.HexToHash("0xabc123").Hex()
			if _, err = s.db.Exec(`UPDATE transactions SET tx_hash=? WHERE request_id=?`, hash, "second-657"); err != nil {
				t.Fatal(err)
			}
			if _, err = s.db.Exec(`INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES(?,?,x'01',1,?,31337,'2026-01-01T00:00:00Z')`, "second-657", hash, common.HexToAddress("0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266").Hex()); err != nil {
				t.Fatal(err)
			}
			if _, err = s.db.Exec(`UPDATE signed_transaction_attempts SET resolved_at='2026-01-01T00:00:01Z' WHERE claim_id='second-657'`); err != nil {
				t.Fatal(err)
			}
			// Modern SQLite enforces immutable journal metadata at the write boundary.
			// A rejected corruption attempt must not poison the durable journal.
			if _, err = s.db.Exec(`UPDATE signed_transaction_attempts SET `+tc.column+`=? WHERE claim_id='second-657'`, tc.value); err == nil {
				t.Fatal("SQLite accepted mutation of protected signed journal metadata")
			}
			var original string
			if err = s.db.QueryRow(`SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id='second-657'`).Scan(&original); err != nil || original != hash {
				t.Fatalf("journal identity changed after rejected mutation: %s %v", original, err)
			}
			if err = s.Close(); err != nil {
				t.Fatal(err)
			}
			s, err = Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			if err = s.db.QueryRow(`SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id='second-657'`).Scan(&original); err != nil || original != hash {
				t.Fatalf("reopened journal changed: %s %v", original, err)
			}
		})
	}
}
