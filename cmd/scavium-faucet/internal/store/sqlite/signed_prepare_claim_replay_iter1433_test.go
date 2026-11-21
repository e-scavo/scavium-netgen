package sqlite

import (
	"context"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/crypto"
)

// A legacy transfer without its signed journal is still durable payout
// evidence. Different transaction hashes must not permit a second payout.
func TestPrepare1433RejectsHistoricalSameClaimReplay(t *testing.T) {
	for _, status := range []string{"sent", "confirmed", "failed", "blob-request"} {
		t.Run(status, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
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
			id := "claim-1433"
			if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
				t.Fatal(err)
			}
			if status == "blob-request" {
				_, err = s.db.ExecContext(ctx, `INSERT INTO transactions(request_id,tx_hash,from_address,to_address,value_wei,status,created_at,updated_at) VALUES (CAST(? AS BLOB),'0x1111111111111111111111111111111111111111111111111111111111111111',?,?, '1','confirmed','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex(), sender.Hex())
			} else {
				_, err = s.db.ExecContext(ctx, `INSERT INTO transactions(request_id,tx_hash,from_address,to_address,value_wei,status,created_at,updated_at) VALUES (?,'0x1111111111111111111111111111111111111111111111111111111111111111',?,?, '1',?,'2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex(), sender.Hex(), status)
			}
			if err != nil {
				t.Fatal(err)
			}
			err = s.PrepareSignedTransaction(ctx, id, signed.Hash(), raw, signed.Nonce(), sender, 31337)
			if err == nil || !strings.Contains(err.Error(), "historical payout transfer") {
				t.Fatalf("historical claim replay accepted: %v", err)
			}
			var count int
			if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&count); err != nil || count != 0 {
				t.Fatalf("journal mutated: %d %v", count, err)
			}
			if _, err = s.db.ExecContext(ctx, `DELETE FROM transactions WHERE CAST(request_id AS TEXT)=?`, id); err != nil {
				t.Fatal(err)
			}
			if err = s.PrepareSignedTransaction(ctx, id, signed.Hash(), raw, signed.Nonce(), sender, 31337); err != nil {
				t.Fatalf("clean claim blocked: %v", err)
			}
		})
	}
}
