package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/crypto"
	"strings"
	"testing"
)

// A durable payout row is historical evidence even when its journal is absent.
// The writer must not prepare the same signed transaction for a new claim.
func TestPrepare1432RejectsHistoricalPayoutHashBeforeCommit(t *testing.T) {
	for _, variant := range []string{"canonical", "uppercase"} {
		t.Run(variant, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			key, err := crypto.GenerateKey()
			if err != nil {
				t.Fatal(err)
			}
			from := crypto.PubkeyToAddress(key.PublicKey)
			signed := signedReconciliationTestTx(t, key)
			raw, err := signed.MarshalBinary()
			if err != nil {
				t.Fatal(err)
			}
			for _, id := range []string{"new-1432", "old-1432"} {
				if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, from.Hex()); err != nil {
					t.Fatal(err)
				}
			}
			hash := signed.Hash().Hex()
			if variant == "uppercase" {
				hash = strings.ToUpper(hash)
			}
			if _, err = s.db.ExecContext(ctx, `INSERT INTO transactions(request_id,tx_hash,from_address,to_address,value_wei,status,created_at,updated_at) VALUES (?,?,?,?,?,'confirmed','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, "old-1432", hash, from.Hex(), from.Hex(), "1"); err != nil {
				t.Fatal(err)
			}
			if err = s.PrepareSignedTransaction(ctx, "new-1432", signed.Hash(), raw, signed.Nonce(), from, 31337); err == nil {
				t.Fatal("historical hash reuse accepted")
			}
			var count int
			if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id='new-1432'`).Scan(&count); err != nil || count != 0 {
				t.Fatalf("journal changed: %d %v", count, err)
			}
			if _, err = s.db.ExecContext(ctx, `DELETE FROM transactions WHERE request_id='old-1432'`); err != nil {
				t.Fatal(err)
			}
			if err = s.PrepareSignedTransaction(ctx, "new-1432", signed.Hash(), raw, signed.Nonce(), from, 31337); err != nil {
				t.Fatalf("valid preparation blocked: %v", err)
			}
		})
	}
}
