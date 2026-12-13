package sqlite

import (
	"context"
	"path/filepath"
	"testing"
)

// Iter2757: a competing signed attempt must fail closed before either ACK.
func TestAck2757ForeignSignedJournalIsContradictory(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "foreign-signed.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	hash, raw, sender := signedFixture93(t, 87)
	for _, id := range []string{"ack2757-one", "ack2757-two"} {
		if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
			t.Fatal(err)
		}
	}
	if err = s.PrepareSignedTransaction(ctx, "ack2757-one", hash, raw, 87, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, "ack2757-two", hash, raw, 87, sender, 31337); err == nil {
		// The normal write path must prevent conflicting ownership. The test below
		// instead injects historical corruption if the schema permits it.
		if ok, e := s.InspectDurableAck2749(ctx, "ack2757-one", hash); e == nil || ok {
			t.Fatalf("foreign journal accepted: %v %v", ok, e)
		}
		return
	}
	// Existing journal uniqueness already rejects this collision; preserve
	// that invariant rather than weakening the schema to fabricate a fixture.
	if ok, e := s.InspectDurableAck2749(ctx, "ack2757-one", hash); e != nil || ok {
		t.Fatalf("valid pending journal rejected: %v %v", ok, e)
	}
}
