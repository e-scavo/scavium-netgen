package sqlite

import (
	"context"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// SQLite julianday rounds away nanosecond ordering. A resolved journal entry
// must not bypass the exact Go chronology check and unlock recovery.
func TestSignedTimestamp897RejectsSubmillisecondReversal(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	hash, signed, sender := signedFixture93(t, 897)
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES('precision897',?,'1','confirmed','2026-01-01T00:00:00Z','2026-03-01T00:00:00Z')`, common.HexToAddress("0x1234").Hex()); err != nil {
		t.Fatal(err)
	}
	prepared := "2026-01-02T00:00:00.123456790Z"
	resolved := "2026-01-02T00:00:00.123456789Z"
	if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES('precision897',?,?,897,?,31337,?,?)`, hash.Hex(), signed, sender.Hex(), prepared, resolved); err != nil {
		t.Fatal(err)
	}
	var sqliteComparison int
	if err := s.db.QueryRowContext(ctx, `SELECT julianday(resolved_at) >= julianday(prepared_at) FROM signed_transaction_attempts WHERE claim_id='precision897'`).Scan(&sqliteComparison); err != nil {
		t.Fatal(err)
	}
	if sqliteComparison != 1 {
		t.Skip("SQLite version preserves submillisecond chronology")
	}
	count := 897
	if _, err := s.inspectSendingRecoveryEvidenceWithCount886(ctx, &count); err == nil || !strings.Contains(err.Error(), "chronology") {
		t.Fatalf("preflight did not reject reversed nanoseconds: %v", err)
	}
	if count != 897 {
		t.Fatalf("preflight published count after failure: %d", count)
	}
	if _, err := s.UnresolvedSignedTransactionCount(ctx); err == nil {
		t.Fatal("count accepted reversed chronology")
	}
	if _, _, err := s.SignedTransactionAttempt(ctx, "precision897"); err == nil {
		t.Fatal("lookup accepted reversed chronology")
	}
	// A repaired history must not be permanently poisoned by an earlier failed read.
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at='2026-01-02T00:00:00.123456791Z' WHERE claim_id='precision897'`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.UnresolvedSignedTransactionCount(ctx); err != nil {
		t.Fatalf("repaired history still rejected: %v", err)
	}
}

// Timestamp chronology is instant-based, not a lexical comparison of offsets.
func TestSignedTimestamp897AcceptsEquivalentOffsetsAndNanosecondForwardOrder(t *testing.T) {
	for _, tc := range []struct{ name, prepared, resolved string }{
		{"equivalent offsets", "2026-01-02T01:00:00+01:00", "2026-01-02T00:00:00Z"},
		{"one nanosecond forward", "2026-01-02T00:00:00.123456789Z", "2026-01-02T00:00:00.123456790Z"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			hash, signed, sender := signedFixture93(t, 897)
			if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES('valid897',?,'1','confirmed','2026-01-01T00:00:00Z','2026-03-01T00:00:00Z')`, common.HexToAddress("0x1234").Hex()); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES('valid897',?,?,897,?,31337,?,?)`, hash.Hex(), signed, sender.Hex(), tc.prepared, tc.resolved); err != nil {
				t.Fatal(err)
			}
			if _, err := s.UnresolvedSignedTransactionCount(ctx); err != nil {
				t.Fatalf("valid history rejected: %v", err)
			}
		})
	}
}
