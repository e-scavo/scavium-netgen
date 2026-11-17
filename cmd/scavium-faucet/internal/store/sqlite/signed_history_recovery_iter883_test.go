package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"testing"
)

// Corrupt resolved history must not be invisible to the read-only recovery
// inventory, even when a separate unresolved attempt is perfectly valid.
func TestSignedHistory883RejectsCorruptResolvedIdentityAcrossRecovery(t *testing.T) {
	for _, tc := range []struct {
		name, field string
		value       any
	}{
		{"sender-zero", "sender_address", "0x0000000000000000000000000000000000000000"},
		{"nonce-text", "nonce", "invalid"},
		{"chain-text", "chain_id", "invalid"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			for _, id := range []string{"resolved883", "pending883"} {
				if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES(?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, common.HexToAddress("0x1234").Hex()); err != nil {
					t.Fatal(err)
				}
			}
			for i, id := range []string{"resolved883", "pending883"} {
				hash, signed, sender := signedFixture93(t, uint64(71+i))
				var err error
				if i == 0 {
					_, err = s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES(?,?,?,?,?,31337,'2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`, id, hash.Hex(), signed, 71+i, sender.Hex())
				} else {
					_, err = s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES(?,?,?,?,?,31337,'2026-01-03T00:00:00Z')`, id, hash.Hex(), signed, 71+i, sender.Hex())
				}
				if err != nil {
					t.Fatal(err)
				}
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET `+tc.field+`=? WHERE claim_id='resolved883'`, tc.value); err != nil {
				t.Fatal(err)
			}
			if _, err := s.UnresolvedSignedTransactionCount(ctx); err == nil {
				t.Fatal("count accepted corrupt resolved identity")
			}
			if _, err := s.ListUnresolvedSignedAttempts(ctx); err == nil {
				t.Fatal("listing accepted corrupt resolved identity")
			}
			if _, _, err := s.SignedTransactionAttempt(ctx, "pending883"); err == nil {
				t.Fatal("lookup accepted corrupt resolved identity")
			}
		})
	}
}
