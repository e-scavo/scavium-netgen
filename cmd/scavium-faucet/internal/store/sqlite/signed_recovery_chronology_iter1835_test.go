package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"testing"
)

// Legacy duplicate unresolved rows can be observed after a damaged index;
// bounded recovery must not select the wrong row when REAL loses one nanosecond.
func TestSignedRecovery1835BoundedAdjacentNanoseconds(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	if _, err := s.db.ExecContext(ctx, `DROP INDEX idx_signed_attempts_single_unresolved`); err != nil {
		t.Fatal(err)
	}
	cases := []struct{ id, stamp string }{
		{"late1835", "2026-11-22T10:00:00.123456790Z"},
		{"early1835", "2026-11-22T11:00:00.123456789+01:00"},
		{"middle1835", "2026-11-22T10:00:00.1234567895Z"},
	}
	for i, tc := range cases {
		if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?, '1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, tc.id, common.HexToAddress("0x1234").Hex()); err != nil {
			t.Fatal(err)
		}
		hash, signed, sender := signedFixture93(t, uint64(1835+i))
		if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES (?,?,?,?,?,31337,?)`, tc.id, hash.Hex(), signed, int64(1835+i), sender.Hex(), tc.stamp); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.listUnresolvedSignedAttemptsLimited323(ctx, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].ClaimID != "early1835" || got[1].ClaimID != "middle1835" {
		t.Fatalf("bounded recovery selected wrong adjacent nanoseconds: %+v", got)
	}
}

// Iter1836: missing and short fractional fields must normalize to the same
// nanosecond scale as full nine-digit timestamps, including offset boundaries.
func TestSignedRecovery1836MixedFractionWidthsAndOffsets(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	if _, err := s.db.ExecContext(ctx, `DROP INDEX idx_signed_attempts_single_unresolved`); err != nil {
		t.Fatal(err)
	}
	cases := []struct{ id, stamp string }{
		{"after1836", "2026-11-22T10:00:00.100000001Z"},
		{"exact1836", "2026-11-22T11:00:00.1+01:00"},
		{"before1836", "2026-11-22T09:59:59.999999999Z"},
		{"zero1836", "2026-11-22T10:00:00Z"},
	}
	for i, tc := range cases {
		if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?, '1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, tc.id, common.HexToAddress("0x1234").Hex()); err != nil {
			t.Fatal(err)
		}
		hash, signed, sender := signedFixture93(t, uint64(1936+i))
		if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES (?,?,?,?,?,31337,?)`, tc.id, hash.Hex(), signed, int64(1936+i), sender.Hex(), tc.stamp); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.listUnresolvedSignedAttemptsLimited323(ctx, 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 || got[0].ClaimID != "before1836" || got[1].ClaimID != "zero1836" || got[2].ClaimID != "exact1836" {
		t.Fatalf("mixed precision bounded chronology: %+v", got)
	}
}
