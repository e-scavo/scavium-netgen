package sqlite

import (
	"context"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
)

// A lost ACK response must be recoverable after process restart without
// reopening the already-paid claim for payout. A distinct queued claim must
// remain eligible once the durable ACK is committed.
func TestAck3206RestartKeepsCommittedPayoutExclusive(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "restart.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"restart_next_3206"} {
		c := testClaim(id)
		c.Status = domain.ClaimStatusQueued
		if _, err = s.CreateClaim(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, "restart_paid_3206", "0x52908400098527886E0F7030069857D2E4169EE7")
	if err != nil {
		t.Fatal(err)
	}
	batch, err := s.DequeueOneForPayout(ctx)
	if err != nil || len(batch) != 0 {
		t.Fatalf("reserve: %v %v", batch, err)
	}
	paid := "restart_paid_3206"
	hash, raw, sender := signedFixture93(t, 106)
	if err = s.PrepareSignedTransaction(ctx, paid, hash, raw, 106, sender, 31337); err != nil {
		t.Fatal(err)
	}
	// An unresolved signed journal must prevent any further reservation.
	if b, e := s.DequeueOneForPayout(ctx); e == nil || len(b) != 0 {
		t.Fatalf("unresolved journal allowed another reservation: %v %v", b, e)
	}
	if err = s.Ack(ctx, paid, domain.Transaction{Hash: hash}); err != nil {
		t.Fatal(err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if ok, e := s.InspectDurableAck2749(ctx, paid, hash); e != nil || !ok {
		t.Fatalf("lost ACK response not recovered: %v %v", ok, e)
	}
	if n, e := s.RecoverReceivedClaims(ctx, 10); e != nil || n != 0 {
		t.Fatalf("unexpected recovery: %d %v", n, e)
	}
	b, e := s.DequeueOneForPayout(ctx)
	if e != nil || len(b) != 1 || b[0].ID == paid {
		t.Fatalf("next payout reservation: %v %v", b, e)
	}
	c, e := s.GetClaim(ctx, paid)
	if e != nil || c.Status != domain.ClaimStatusSent {
		t.Fatalf("paid claim replayed: %v %v", c, e)
	}
}

// Losing the process before the ACK commits must not release an unresolved
// signed journal or authorize a second payout after reopening the database.
func TestAck3207RestartBeforeCommitRetainsSignedBarrier(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "pending.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	c := testClaim("restart_waiting_3207")
	if _, err = s.CreateClaim(ctx, c); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?, '1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, "restart_signed_3207", "0x52908400098527886E0F7030069857D2E4169EE7"); err != nil {
		t.Fatal(err)
	}
	hash, raw, sender := signedFixture93(t, 107)
	if err = s.PrepareSignedTransaction(ctx, "restart_signed_3207", hash, raw, 107, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if ok, e := s.InspectDurableAck2749(ctx, "restart_signed_3207", hash); e != nil || ok {
		t.Fatalf("uncommitted ACK certified: %v %v", ok, e)
	}
	if b, e := s.DequeueOneForPayout(ctx); e == nil || len(b) != 0 {
		t.Fatalf("pending signed payout released after restart: %v %v", b, e)
	}
	if c, e := s.GetClaim(ctx, "restart_signed_3207"); e != nil || c.Status != domain.ClaimStatusSending {
		t.Fatalf("pending signed state changed: %v %v", c, e)
	}
}
