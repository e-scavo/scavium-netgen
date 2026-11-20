package sqlite

import (
	"context"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"

	"github.com/ethereum/go-ethereum/crypto"
)

// Iter777: an aliased claim identifier or malformed selected journal must
// fail closed without changing the request, journal, or transaction history.
func TestResolution777RejectsAliasedIdentityAndMalformedJournal(t *testing.T) {
	cases := []struct{ name, mutation string }{
		{"blob-request-id", `UPDATE requests SET id=CAST(id AS BLOB) WHERE id='primary-777'`},
		{"blob-journal-claim", `UPDATE signed_transaction_attempts SET claim_id=CAST(claim_id AS BLOB) WHERE claim_id='primary-777'`},
		{"blob-movement-request", `INSERT INTO transactions(request_id,tx_hash,from_address,to_address,value_wei,status,created_at,updated_at) VALUES (CAST('primary-777' AS BLOB),'0xdead','from','to','1','confirmed','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`},
		{"blob-selected-hash", `UPDATE signed_transaction_attempts SET tx_hash=CAST(tx_hash AS BLOB) WHERE claim_id='primary-777'`},
		{"text-selected-signed", `UPDATE signed_transaction_attempts SET signed_tx=CAST(signed_tx AS TEXT) WHERE claim_id='primary-777'`},
		{"blob-selected-sender", `UPDATE signed_transaction_attempts SET sender_address=CAST(sender_address AS BLOB) WHERE claim_id='primary-777'`},
	}
	for _, tc := range cases {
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
			if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES ('primary-777',?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, sender.Hex()); err != nil {
				t.Fatal(err)
			}
			if err = s.PrepareSignedTransaction(ctx, "primary-777", signed.Hash(), raw, signed.Nonce(), sender, 31337); err != nil {
				t.Fatal(err)
			}
			if _, err = s.db.ExecContext(ctx, tc.mutation); err != nil {
				t.Fatal(err)
			}
			evidence := chain.SignedAttemptInspection{Hash: signed.Hash(), ReceiptFound: true, Confirmed: true, BlockNumber: 100, BlockHash: common.HexToHash("0x1234"), GasUsed: 21000, Confirmations: 2}
			err = s.ResolveConfirmedSignedAttempt(ctx, "primary-777", evidence)
			if err == nil || !strings.Contains(err.Error(), "malformed") {
				t.Fatalf("malformed identity accepted or wrong error: %v", err)
			}
			var confirmed int
			if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM requests WHERE CAST(id AS TEXT)='primary-777' AND status='confirmed'`).Scan(&confirmed); err != nil || confirmed != 0 {
				t.Fatalf("request confirmed: %d %v", confirmed, err)
			}
			var resolved int
			if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE CAST(claim_id AS TEXT)='primary-777' AND resolved_at IS NOT NULL`).Scan(&resolved); err != nil || resolved != 0 {
				t.Fatalf("journal resolved: %d %v", resolved, err)
			}
			var added int
			if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE CAST(request_id AS TEXT)='primary-777' AND tx_hash=?`, signed.Hash().Hex()).Scan(&added); err != nil || added != 0 {
				t.Fatalf("payout inserted: %d %v", added, err)
			}
		})
	}
}
