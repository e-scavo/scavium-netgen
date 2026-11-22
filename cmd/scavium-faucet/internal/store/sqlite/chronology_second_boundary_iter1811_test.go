package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
)

func TestStrandedRecovery1811SecondBoundary(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, tc := range []struct{ id, stamp string }{
		{"recovery1811_before", "2026-11-22T10:00:00.999999999Z"},
		{"recovery1811_after", "2026-11-22T11:00:01.000000001+01:00"},
		{"recovery1811_middle", "2026-11-22T10:00:01Z"},
	} {
		c := testClaim(tc.id)
		c.Status = domain.ClaimStatusSending
		if _, err := s.CreateClaim(ctx, c); err != nil {
			t.Fatal(err)
		}
		if _, err := s.db.ExecContext(ctx, `UPDATE requests SET updated_at=? WHERE id=?`, tc.stamp, tc.id); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.ListStrandedSendingReservations(ctx)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"recovery1811_before", "recovery1811_middle", "recovery1811_after"}
	if len(got) != len(want) {
		t.Fatalf("got %d", len(got))
	}
	for i, id := range want {
		if got[i].ClaimID != id {
			t.Fatalf("index %d: got %s want %s", i, got[i].ClaimID, id)
		}
	}
}

func TestSignedRecovery1812SecondBoundaryBounded(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	if _, err := s.db.ExecContext(ctx, `DROP INDEX idx_signed_attempts_single_unresolved`); err != nil {
		t.Fatal(err)
	}
	for i, tc := range []struct{ id, stamp string }{
		{"signed1812_before", "2026-11-22T10:00:00.999999999Z"},
		{"signed1812_after", "2026-11-22T11:00:01.000000001+01:00"},
		{"signed1812_middle", "2026-11-22T10:00:01Z"},
	} {
		if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?, '1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, tc.id, common.HexToAddress("0x1234").Hex()); err != nil {
			t.Fatal(err)
		}
		hash, signed, signer := signedFixture93(t, uint64(200+i))
		if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts (claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES (?,?,?,?,?,31337,?)`, tc.id, hash.Hex(), signed, int64(200+i), signer.Hex(), tc.stamp); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.listUnresolvedSignedAttemptsLimited323(ctx, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].ClaimID != "signed1812_before" || got[1].ClaimID != "signed1812_middle" {
		t.Fatalf("bounded journal chronology: %+v", got)
	}
}
