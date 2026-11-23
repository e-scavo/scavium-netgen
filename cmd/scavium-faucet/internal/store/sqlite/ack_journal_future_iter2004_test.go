package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2004-2005: canonical timestamps in the future are not valid payout
// evidence. Ack must not mutate either request or journal on rejection.
func TestAck2004RejectsFutureSignedJournalEvidence(t *testing.T) {
	for _, col := range []string{"prepared_at", "resolved_at"} {
		t.Run(col, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			id := "ack-future-2004"
			if _, err := s.db.ExecContext(ctx, `INSERT INTO requests (id,address,amount_wei,status,created_at,updated_at) VALUES (?, ?, '1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, common.HexToAddress("0x1234").Hex()); err != nil {
				t.Fatal(err)
			}
			hash, signed, sender := signedFixture93(t, 7)
			if err := s.PrepareSignedTransaction(ctx, id, hash, signed, 7, sender, 31337); err != nil {
				t.Fatal(err)
			}
			var original any
			if err := s.db.QueryRowContext(ctx, `SELECT `+col+` FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&original); err != nil {
				t.Fatal(err)
			}
			future := formatTime(time.Now().UTC().Add(24 * time.Hour))
			if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET `+col+`=? WHERE claim_id=?`, future, id); err != nil {
				t.Fatal(err)
			}
			if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); !errors.Is(err, ErrUnresolvedSignedTransaction) {
				t.Fatalf("future journal accepted: %v", err)
			}
			var status string
			if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
				t.Fatal(err)
			}
			if status != "sending" {
				t.Fatalf("claim mutated: %s", status)
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET `+col+`=? WHERE claim_id=?`, original, id); err != nil {
				t.Fatal(err)
			}
			if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); err != nil {
				t.Fatalf("repaired journal: %v", err)
			}
		})
	}
}
