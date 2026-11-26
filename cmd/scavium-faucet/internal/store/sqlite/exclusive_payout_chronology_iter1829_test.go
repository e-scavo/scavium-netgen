package sqlite

import (
	"context"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter1829: reservation must never treat a resolved journal whose timestamp
// predates preparation by a nanosecond as safe historical evidence. The
// snapshot-scoped Go chronology gate remains authoritative without a second
// rounded julianday predicate in the conditional UPDATE.
func TestExclusivePayout1829HistoricalNanosecondInversionFailsClosed(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	queued := testClaim("payout1829_queued")
	queued.Status = domain.ClaimStatusQueued
	if _, err := s.CreateClaim(ctx, queued); err != nil {
		t.Fatal(err)
	}
	historical := testClaim("payout1829_historical")
	historical.Status = domain.ClaimStatusFailed
	if _, err := s.CreateClaim(ctx, historical); err != nil {
		t.Fatal(err)
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts (claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES (?,?,?,?,?,?,?,?)`, historical.ID, "0x"+strings.Repeat("a", 64), []byte{1}, 1829, "0x"+strings.Repeat("b", 40), 31337, "2026-11-22T12:00:00.000000002Z", "2026-11-22T12:00:00.000000001Z")
	if err == nil {
		t.Fatal("versioned signed journal accepted inverted chronology on insert")
	}
	// A rejected historical corruption cannot poison the next eligible claim.
	got, err := s.DequeueOneForPayout(ctx)
	if err != nil || len(got) != 1 || got[0].ID != queued.ID {
		t.Fatalf("rejected corrupt journal prevented clean payout: %v, %v", got, err)
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, queued.ID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != string(domain.ClaimStatusSending) {
		t.Fatalf("clean reservation not acquired after rejected corruption: %s", status)
	}
}

// Iter1830: a resolved historical journal with equivalent RFC3339Nano instants
// in different timezone offsets must not itself prevent a new reservation.
// The pending journal and duplicate-nonce protections remain unchanged.
func TestExclusivePayout1830ResolvedOffsetHistoryAllowsReservation(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	queued := testClaim("payout1830_queued")
	queued.Status = domain.ClaimStatusQueued
	if _, err := s.CreateClaim(ctx, queued); err != nil {
		t.Fatal(err)
	}
	historical := testClaim("payout1830_historical")
	historical.Status = domain.ClaimStatusFailed
	if _, err := s.CreateClaim(ctx, historical); err != nil {
		t.Fatal(err)
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts (claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES (?,?,?,?,?,?,?,?)`, historical.ID, "0x"+strings.Repeat("c", 64), []byte{1}, 1830, "0x"+strings.Repeat("d", 40), 31337, "2026-11-22T12:00:00.999999999Z", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at=? WHERE claim_id=?`, "2026-11-22T07:00:00.999999999-05:00", historical.ID); err != nil {
		t.Fatal(err)
	}
	got, err := s.DequeueOneForPayout(ctx)
	if err != nil || len(got) != 1 || got[0].ID != queued.ID {
		t.Fatalf("valid resolved history should allow reservation: %v, %v", got, err)
	}
}
