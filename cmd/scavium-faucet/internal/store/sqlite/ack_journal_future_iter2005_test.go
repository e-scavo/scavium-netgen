package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2005: a committed future-dated journal from another SQLite connection
// must block acknowledgement; repairing the durable record restores progress.
func TestAck2005RejectsCommittedFutureJournalFromOtherConnection(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	const id = "ack-future-2005"
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests (id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, common.HexToAddress("0x1234").Hex()); err != nil {
		t.Fatal(err)
	}
	hash, signed, sender := signedFixture93(t, 7)
	if err := s.PrepareSignedTransaction(ctx, id, hash, signed, 7, sender, 31337); err != nil {
		t.Fatal(err)
	}
	// A distinct connection to the same on-disk DB simulates another process.
	other, err := s.db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	var original string
	if err := other.QueryRowContext(ctx, `SELECT prepared_at FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&original); err != nil {
		t.Fatal(err)
	}
	if _, err := other.ExecContext(ctx, `UPDATE signed_transaction_attempts SET prepared_at=? WHERE claim_id=?`, formatTime(time.Now().UTC().Add(48*time.Hour)), id); err != nil {
		t.Fatal(err)
	}
	if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); !errors.Is(err, ErrUnresolvedSignedTransaction) {
		t.Fatalf("accepted future preparation: %v", err)
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "sending" {
		t.Fatalf("mutated claim: %s", status)
	}
	if _, err := other.ExecContext(ctx, `UPDATE signed_transaction_attempts SET prepared_at=? WHERE claim_id=?`, original, id); err != nil {
		t.Fatal(err)
	}
	if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); err != nil {
		t.Fatalf("repaired journal: %v", err)
	}
}
