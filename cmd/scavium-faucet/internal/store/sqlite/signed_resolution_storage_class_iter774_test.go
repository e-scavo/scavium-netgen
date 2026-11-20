package sqlite

import (
	"context"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"

	"github.com/ethereum/go-ethereum/crypto"
)

// Iter774: corrupted SQLite storage classes must not conceal a previously
// attributed transfer from the journal and historical collision barriers.
func TestResolution774RejectsBlobEncodedHistoricalIdentities(t *testing.T) {
	for _, tc := range []struct {
		name    string
		journal bool
	}{
		{"unresolved-journal-hash", true},
		{"historical-transaction-hash", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			s := openTempStore(t)
			defer s.Close()
			key, err := crypto.GenerateKey()
			if err != nil {
				t.Fatal(err)
			}
			sender := crypto.PubkeyToAddress(key.PublicKey)
			signed := signedReconciliationTestTx(t, key)
			raw, err := signed.MarshalBinary()
			if err != nil {
				t.Fatal(err)
			}
			for _, id := range []string{"primary-774", "historical-774"} {
				if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
					t.Fatal(err)
				}
			}
			if err := s.PrepareSignedTransaction(ctx, "primary-774", signed.Hash(), raw, signed.Nonce(), sender, 31337); err != nil {
				t.Fatal(err)
			}
			if tc.journal {
				// Corrupt historical journal rows must be inspected even if the
				// active unresolved-attempt uniqueness fence is bypassed.
				if _, err := s.db.ExecContext(ctx, `DROP INDEX idx_signed_attempts_single_unresolved`); err != nil {
					t.Fatal(err)
				}
				if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES (?,?,?,?,?,31337,'2026-01-01T00:00:00Z')`, "historical-774", []byte(signed.Hash().Hex()), raw, signed.Nonce()+1, sender.Hex()); err != nil {
					t.Fatal(err)
				}
			} else {
				if _, err := s.db.ExecContext(ctx, `INSERT INTO transactions(request_id,tx_hash,from_address,to_address,value_wei,status,created_at,updated_at) VALUES (?,?,'from','to','1','confirmed','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, "historical-774", []byte(signed.Hash().Hex())); err != nil {
					t.Fatal(err)
				}
			}
			evidence := chain.SignedAttemptInspection{Hash: signed.Hash(), ReceiptFound: true, Confirmed: true, BlockNumber: 100, BlockHash: common.HexToHash("0x1234"), GasUsed: 21000, Confirmations: 2}
			err = s.ResolveConfirmedSignedAttempt(ctx, "primary-774", evidence)
			if err == nil || !strings.Contains(err.Error(), "malformed") {
				t.Fatalf("blob alias accepted or wrong rejection: %v", err)
			}
			var status string
			if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id='primary-774'`).Scan(&status); err != nil || status != "sending" {
				t.Fatalf("request changed: %s %v", status, err)
			}
			var unresolved, movements int
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id='primary-774' AND resolved_at IS NULL`).Scan(&unresolved); err != nil || unresolved != 1 {
				t.Fatalf("journal changed: %d %v", unresolved, err)
			}
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id='primary-774'`).Scan(&movements); err != nil || movements != 0 {
				t.Fatalf("movement inserted: %d %v", movements, err)
			}
		})
	}
}
