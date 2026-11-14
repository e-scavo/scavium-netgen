package sqlite

import (
	"context"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

func TestJournalReadRejectsCryptographicCorruptionIter94(t *testing.T) {
	for _, tc := range []struct {
		name, column string
		value        any
	}{
		{"nonce", "nonce", int64(999)},
		{"chain", "chain_id", int64(1)},
		{"sender", "sender_address", common.HexToAddress("0x9876").Hex()},
		{"hash", "tx_hash", common.HexToHash("0x1234").Hex()},
		{"bytes", "signed_tx", []byte{0x01, 0x02}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			_, err := s.db.ExecContext(ctx, `INSERT INTO requests (id,address,amount_wei,status,created_at,updated_at) VALUES ('journal94','0x1234','1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`)
			if err != nil {
				t.Fatal(err)
			}
			hash, signed, sender := signedFixture93(t, 7)
			if err := s.PrepareSignedTransaction(ctx, "journal94", hash, signed, 7, sender, 31337); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET `+tc.column+` = ? WHERE claim_id = 'journal94'`, tc.value); err != nil {
				t.Fatal(err)
			}
			if _, err := s.ListUnresolvedSignedAttempts(ctx); err == nil {
				t.Fatal("corrupt journal row accepted")
			}
		})
	}
}

func TestSignedTransactionAttemptRejectsMalformedHashIter94(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests (id,address,amount_wei,status,created_at,updated_at) VALUES ('journal94','0x1234','1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	hash, signed, sender := signedFixture93(t, 7)
	if err := s.PrepareSignedTransaction(ctx, "journal94", hash, signed, 7, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET tx_hash='not-a-hash' WHERE claim_id='journal94'`); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.SignedTransactionAttempt(ctx, "journal94"); err == nil {
		t.Fatal("malformed journal hash accepted")
	}
}
