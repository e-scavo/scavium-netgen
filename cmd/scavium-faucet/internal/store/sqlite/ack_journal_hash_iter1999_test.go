package sqlite

import (
	"context"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter1999: Ack must not let HexToHash's truncation/padding normalize
// malformed durable signed hashes into an apparently matching transaction.
func TestAck1999RejectsMalformedJournalHashWithoutMutation(t *testing.T) {
	for _, bad := range []string{"0x1234", "0x" + strings.Repeat("z", 64), "0x" + strings.Repeat("0", 62) + "12", "0X" + strings.Repeat("1", 64)} {
		t.Run(bad[:min(10, len(bad))], func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			const id = "ack-hash-1999"
			if _, err := s.db.ExecContext(ctx, `INSERT INTO requests (id,address,amount_wei,status,created_at,updated_at) VALUES (?, ?, '1', 'sending', '2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, common.HexToAddress("0x1234").Hex()); err != nil {
				t.Fatal(err)
			}
			hash, signed, sender := signedFixture93(t, 7)
			if err := s.PrepareSignedTransaction(ctx, id, hash, signed, 7, sender, 31337); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET tx_hash=? WHERE claim_id=?`, bad, id); err != nil {
				t.Fatal(err)
			}
			if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); err == nil {
				t.Fatal("accepted malformed journal hash")
			}
			var status string
			if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
				t.Fatal(err)
			}
			if status != "sending" {
				t.Fatalf("unexpected mutation: %s", status)
			}
		})
	}
}
