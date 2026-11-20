package sqlite

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"testing"

	"github.com/ethereum/go-ethereum/common"

	"github.com/ethereum/go-ethereum/crypto"
)

// A prior claim's journal is not allowed to authorize the same signed EVM
// transfer for another claim, regardless of its resolution or SQLite type.
func TestResolution926HistoricalJournalCollision(t *testing.T) {
	for _, tc := range []struct {
		name, field string
		value       func(string) any
		resolved    bool
	}{
		{"blob-hash-unresolved", "tx_hash", func(v string) any { return []byte(v) }, false},
		{"blob-hash-resolved", "tx_hash", func(v string) any { return []byte(v) }, true},
		{"blob-sender-resolved", "sender_address", func(v string) any { return []byte(v) }, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			key, err := crypto.GenerateKey()
			if err != nil {
				t.Fatal(err)
			}
			signed := signedReconciliationTestTx(t, key)
			raw, err := signed.MarshalBinary()
			if err != nil {
				t.Fatal(err)
			}
			from := crypto.PubkeyToAddress(key.PublicKey)
			for _, id := range []string{"victim926", "other926"} {
				if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, from.Hex()); err != nil {
					t.Fatal(err)
				}
			}
			if err := s.PrepareSignedTransaction(ctx, "victim926", signed.Hash(), raw, signed.Nonce(), from, 31337); err != nil {
				t.Fatal(err)
			}
			// Use a distinct hash and nonce initially to respect the UNIQUE hash index.
			// The physical BLOB identity is introduced only after insertion.
			// The unresolved singleton index normally prevents this adversarial
			// fixture. Drop it only for the deliberately corrupted-history
			// scenario; production keeps the index intact.
			if !tc.resolved {
				if _, err := s.db.ExecContext(ctx, `DROP INDEX idx_signed_attempts_single_unresolved`); err != nil {
					t.Fatal(err)
				}
			}
			resolvedAt := any(nil)
			if tc.resolved {
				resolvedAt = "2026-01-01T00:00:00Z"
			}
			if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts
    (claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at)
    VALUES ('other926','0xaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa',?,99,?,31337,'2026-01-01T00:00:00Z',?)`, raw, from.Hex(), resolvedAt); err != nil {
				t.Fatal(err)
			}
			if tc.field == "sender_address" {
				if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET nonce=? WHERE claim_id='other926'`, signed.Nonce()); err != nil {
					t.Fatal(err)
				}
			}
			value := signed.Hash().Hex()
			if tc.field == "sender_address" {
				value = from.Hex()
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET `+tc.field+`=? WHERE claim_id='other926'`, tc.value(value)); err != nil {
				t.Fatal(err)
			}
			if tc.resolved {
				if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at='2026-01-01T00:00:00Z' WHERE claim_id='other926'`); err != nil {
					t.Fatal(err)
				}
			}
			evidence := chain.SignedAttemptInspection{Hash: signed.Hash(), ReceiptFound: true, Confirmed: true, BlockNumber: 100, BlockHash: common.HexToHash("0x1234"), GasUsed: 21000, Confirmations: 2}
			if err := s.ResolveConfirmedSignedAttempt(ctx, "victim926", evidence); err == nil {
				t.Fatal("accepted conflicting historical signed transfer")
			}
			var status string
			if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id='victim926'`).Scan(&status); err != nil || status != "sending" {
				t.Fatalf("payout mutated: %s %v", status, err)
			}
		})
	}
}
