package sqlite

import (
	"bytes"
	"context"
	"path/filepath"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// Iterations 652-654: direct operator reads must verify the same cryptographic
// evidence as bulk reconciliation, including after a real SQLite reopen.
func TestSignedAttemptLookup654PersistentCryptographicIntegrity(t *testing.T) {
	for _, tc := range []struct {
		name, column string
		corrupt      func(hash common.Hash, signed []byte, sender common.Address) any
	}{
		{"signed bytes", "signed_tx", func(_ common.Hash, _ []byte, _ common.Address) any { return []byte{0x01} }},
		{"nonce", "nonce", func(_ common.Hash, _ []byte, _ common.Address) any { return int64(99) }},
		{"chain", "chain_id", func(_ common.Hash, _ []byte, _ common.Address) any { return int64(1) }},
		{"sender", "sender_address", func(_ common.Hash, _ []byte, _ common.Address) any { return common.HexToAddress("0x1234").Hex() }},
		{"hash", "tx_hash", func(_ common.Hash, _ []byte, _ common.Address) any { return common.HexToHash("0x1234").Hex() }},
		{"nonce storage class", "nonce", func(_ common.Hash, _ []byte, _ common.Address) any { return []byte("7") }},
		{"signed storage class", "signed_tx", func(_ common.Hash, signed []byte, _ common.Address) any { return string(signed) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			path := filepath.Join(t.TempDir(), "journal.db")
			s, err := openFreshDurableTestStore6569_6(t, path)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = s.db.Exec(`INSERT INTO requests (id,address,amount_wei,status,created_at,updated_at) VALUES ('lookup654','0x1234','1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`); err != nil {
				t.Fatal(err)
			}
			hash, signed, sender := signedFixture93(t, 7)
			if err = s.PrepareSignedTransaction(ctx, "lookup654", hash, signed, 7, sender, 31337); err != nil {
				t.Fatal(err)
			}
			if got, raw, e := s.SignedTransactionAttempt(ctx, "lookup654"); e != nil || got != hash || !bytes.Equal(raw, signed) {
				t.Fatalf("valid read: %v", e)
			}
			if _, err = s.db.Exec(`UPDATE signed_transaction_attempts SET `+tc.column+`=? WHERE claim_id='lookup654'`, tc.corrupt(hash, signed, sender)); err != nil {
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
			if _, _, err = s.SignedTransactionAttempt(ctx, "lookup654"); err == nil {
				t.Fatal("accepted corrupted durable evidence")
			}
		})
	}
}

func TestSignedAttemptLookup654RejectsMissingArguments(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	if _, _, err := s.SignedTransactionAttempt(nil, "x"); err == nil {
		t.Fatal("nil context accepted")
	}
	if _, _, err := s.SignedTransactionAttempt(context.Background(), ""); err == nil {
		t.Fatal("empty claim accepted")
	}
}
