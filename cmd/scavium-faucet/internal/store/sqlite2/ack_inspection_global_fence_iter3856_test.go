package sqlite

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A readback cannot grant permission to continue while a different sender's
// broadcast is unresolved, even if this claim was acknowledged previously.
func TestAck3856ReadbackRespectsGlobalRPCFence(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "readback-global-fence.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	hash, raw, sender := signedFixture93(t, 94)
	id := "readback-global-fence-3856"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, id, hash, raw, 94, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err = s.Ack(ctx, id, domain.Transaction{Hash: hash}); err != nil {
		t.Fatal(err)
	}
	if ok, e := s.InspectDurableAck2749(ctx, id, hash); e != nil || !ok {
		t.Fatalf("baseline: %v %v", ok, e)
	}
	if _, err = s.db.ExecContext(ctx, `INSERT INTO broadcast_inflight(id,claim_id,tx_hash) VALUES(1,'other-unresolved-3856',?)`, hash.Hex()); err != nil {
		t.Fatal(err)
	}
	if ok, e := s.InspectDurableAck2749(ctx, id, hash); ok || e == nil || !strings.Contains(e.Error(), "global RPC") {
		t.Fatalf("global fence bypassed: %v %v", ok, e)
	}
	if _, err = s.db.ExecContext(ctx, `DELETE FROM broadcast_inflight WHERE id=1`); err != nil {
		t.Fatal(err)
	}
	if ok, e := s.InspectDurableAck2749(ctx, id, hash); e != nil || !ok {
		t.Fatalf("after fence resolved: %v %v", ok, e)
	}
}
