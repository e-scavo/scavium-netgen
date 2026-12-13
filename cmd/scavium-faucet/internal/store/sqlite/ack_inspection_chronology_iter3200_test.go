package sqlite

import (
	"context"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

func TestAck3200RejectsResolutionBeforePreparationInSnapshot(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "ack3200.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	hash, raw, sender := signedFixture93(t, 97)
	id := "ack3200"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, id, hash, raw, 97, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err = s.Ack(ctx, id, domain.Transaction{Hash: hash}); err != nil {
		t.Fatal(err)
	}
	var original string
	if err = s.db.QueryRowContext(ctx, `SELECT prepared_at FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&original); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		prepared, resolved string
		valid              bool
	}{
		{"2026-01-02T00:00:00Z", "2026-01-01T23:59:59Z", false},
		{"not-a-time", "2026-01-02T00:00:00Z", false},
		{"2026-01-01T00:00:00.000000001Z", "2026-01-01T00:00:00Z", false},
		{"2026-01-01T01:00:00+01:00", "2026-01-01T00:00:00Z", true},
		{"2026-01-01T00:00:00Z", "2026-01-01T00:00:00.000000001Z", true},
		{time.Now().Add(24 * time.Hour).Format(time.RFC3339Nano), time.Now().Add(48 * time.Hour).Format(time.RFC3339Nano), false},
		{"2026-01-01T00:00:00Z", time.Now().Add(24 * time.Hour).Format(time.RFC3339Nano), false},
	} {
		if _, err = s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET prepared_at=?,resolved_at=? WHERE claim_id=?`, tc.prepared, tc.resolved, id); err != nil {
			t.Fatal(err)
		}
		ok, e := s.InspectDurableAck2749(ctx, id, hash)
		if tc.valid && (e != nil || !ok) {
			t.Fatalf("valid chronology %q %q: %v %v", tc.prepared, tc.resolved, ok, e)
		}
		if !tc.valid && (e == nil || ok) {
			t.Fatalf("invalid chronology %q %q: %v %v", tc.prepared, tc.resolved, ok, e)
		}
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET prepared_at=?,resolved_at=? WHERE claim_id=?`, original, original, id); err != nil {
		t.Fatal(err)
	}
	if ok, e := s.InspectDurableAck2749(ctx, id, hash); e != nil || !ok {
		t.Fatalf("restored evidence: %v %v", ok, e)
	}
}
