package sqlite

import (
	"context"
	"path/filepath"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A timezone-offset representation of the same instant is not corrupt.
func TestAck6294ValidClaimTimestampOffset(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "claim-offset.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	hash, raw, sender := signedFixture93(t, 253)
	const id = "claim6294"
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err := s.PrepareSignedTransaction(ctx, id, hash, raw, 253, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET created_at='2026-01-01T01:00:00+01:00' WHERE id=?`, id); err != nil {
		t.Fatal(err)
	}
	if ok, err := s.InspectDurableAck2749(ctx, id, hash); err != nil || !ok {
		t.Fatalf("valid offset timestamp rejected: %v %v", ok, err)
	}
}

func TestMaintenance6294AcceptsValidTimestampOffset(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "marker-offset.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE schema_migrations SET applied_at='2026-01-01T01:00:00+01:00' WHERE name=(SELECT min(name) FROM schema_migrations)`); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if err := VerifyExistingAbuseIPMaintenanceContext(ctx, path); err != nil {
		t.Fatalf("valid offset timestamp rejected: %v", err)
	}
}
