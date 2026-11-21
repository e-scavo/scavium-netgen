package sqlite

import (
	"context"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// Iter1443: resolved historical journals are still immutable ownership of an
// EVM transaction hash, even when their sender/nonce metadata is inconsistent
// with the candidate. The reader contract is unchanged; only preparation is
// denied before the durable INSERT.
func TestPrepare1443RejectsResolvedCrossClaimHashReuse(t *testing.T) {
	for _, variant := range []string{"canonical", "uppercase"} {
		t.Run(variant, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			hash, raw, sender := signedFixture93(t, 12)
			for _, id := range []string{"old1443", "new1443"} {
				if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
					t.Fatal(err)
				}
			}
			priorHash := hash.Hex()
			if variant == "uppercase" {
				priorHash = strings.ToUpper(priorHash)
			}
			// Deliberately different nonce and sender: the nonce ownership gate
			// cannot detect the conflict, but the signed hash must remain owned.
			if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES(?,?,x'01',99,?,31337,'2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`, "old1443", priorHash, common.HexToAddress("0x1234").Hex()); err != nil {
				t.Fatal(err)
			}
			if err := s.PrepareSignedTransaction(ctx, "new1443", hash, raw, 12, sender, 31337); err == nil || !strings.Contains(err.Error(), "hash already journaled") {
				t.Fatalf("hash reused: %v", err)
			}
			var n int
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id='new1443'`).Scan(&n); err != nil || n != 0 {
				t.Fatalf("partial commit: %d %v", n, err)
			}
			if _, err := s.db.ExecContext(ctx, `DELETE FROM signed_transaction_attempts WHERE claim_id='old1443'`); err != nil {
				t.Fatal(err)
			}
			if err := s.PrepareSignedTransaction(ctx, "new1443", hash, raw, 12, sender, 31337); err != nil {
				t.Fatalf("valid preparation blocked: %v", err)
			}
		})
	}
}
