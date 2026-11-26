package sqlite

import (
	"context"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestStrandedReservationsInventory99(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, id := range []string{"orphan_99", "signed_99"} {
		c := testClaim(id)
		c.Status = domain.ClaimStatusSending
		if _, err := s.CreateClaim(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES ('signed_99','0x1234',x'01',1,'0x1234',1,'2026-01-01T00:00:00Z',NULL)`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at='2026-01-02T00:00:00Z' WHERE claim_id='signed_99'`); err != nil {
		t.Fatal(err)
	}
	items, err := s.ListStrandedSendingReservations(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("got %d sending reservations", len(items))
	}
	byID := make(map[string]StrandedReservation)
	for _, item := range items {
		byID[item.ClaimID] = item
	}
	if byID["orphan_99"].HasSignedHistory || !byID["signed_99"].HasSignedHistory {
		t.Fatalf("incorrect signed history flags: %+v", items)
	}
	for _, id := range []string{"orphan_99", "signed_99"} {
		c, err := s.GetClaim(ctx, id)
		if err != nil || c.Status != domain.ClaimStatusSending {
			t.Fatalf("inventory changed %s: %v %v", id, c.Status, err)
		}
	}
}

func TestStrandedReservationsMissingJournalFailsClosed99(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	if _, err := s.db.Exec(`DROP TABLE signed_transaction_attempts`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ListStrandedSendingReservations(context.Background()); err == nil {
		t.Fatal("missing journal accepted")
	}
}
