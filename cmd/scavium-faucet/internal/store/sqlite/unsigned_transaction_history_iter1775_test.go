package sqlite

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
)

// Iter1775: a transaction row is evidence of an attempted payout even when
// the signed-attempt journal was lost. Neither unsigned cleanup path may
// requeue the claim or incorrectly dead-letter it.
func TestUnsignedCleanup1775RejectsTransactionHistory(t *testing.T) {
	for _, op := range []struct {
		name string
		run  func(*Store, context.Context, string) error
	}{
		{"release", func(s *Store, ctx context.Context, id string) error { return s.ReleaseUnsentClaim(ctx, id) }},
		{"fail_retry", func(s *Store, ctx context.Context, id string) error { return s.Fail(ctx, id, "network error", 3) }},
		{"fail_terminal", func(s *Store, ctx context.Context, id string) error { return s.Fail(ctx, id, "network error", 1) }},
	} {
		t.Run(op.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			c := testClaim("unsigned1775")
			c.Status = domain.ClaimStatusSending
			if _, err := s.CreateClaim(ctx, c); err != nil {
				t.Fatal(err)
			}
			_, err := s.db.ExecContext(ctx, `INSERT INTO transactions (request_id, tx_hash, from_address, to_address, value_wei, status, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, c.ID, "0x1775", "0x01", "0x02", "1", "sent", "2026-01-01T00:00:00Z", "2026-01-01T00:00:00Z")
			if err != nil {
				t.Fatal(err)
			}
			if err := op.run(s, ctx, c.ID); err == nil {
				t.Fatal("unsigned cleanup accepted historical transaction")
			}
			got, err := s.GetClaim(ctx, c.ID)
			if err != nil {
				t.Fatal(err)
			}
			if got.Status != domain.ClaimStatusSending || got.RetryCount != 0 {
				t.Fatalf("mutated status=%s retry=%d", got.Status, got.RetryCount)
			}
		})
	}
}

// Iter1776: a second process sharing the database must see the historical
// transaction inserted by the first process, even without a signed journal.
func TestUnsignedCleanup1776CrossConnectionHistory(t *testing.T) {
	for _, op := range []struct {
		name string
		run  func(*Store, context.Context, string) error
	}{
		{"release", func(s *Store, ctx context.Context, id string) error { return s.ReleaseUnsentClaim(ctx, id) }},
		{"fail", func(s *Store, ctx context.Context, id string) error { return s.Fail(ctx, id, "rpc timeout", 3) }},
	} {
		t.Run(op.name, func(t *testing.T) {
			first := openTempStore(t)
			defer first.Close()
			var seq int
			var name, path string
			if err := first.db.QueryRow(`PRAGMA database_list`).Scan(&seq, &name, &path); err != nil {
				t.Fatal(err)
			}
			second, err := Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer second.Close()
			ctx := context.Background()
			c := testClaim("cross1776")
			c.Status = domain.ClaimStatusSending
			if _, err := first.CreateClaim(ctx, c); err != nil {
				t.Fatal(err)
			}
			_, err = first.db.ExecContext(ctx, `INSERT INTO transactions (request_id, tx_hash, from_address, to_address, value_wei, status, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, c.ID, "0x1776", "0x01", "0x02", "1", "sent", "2026-01-01T00:00:00Z", "2026-01-01T00:00:00Z")
			if err != nil {
				t.Fatal(err)
			}
			if err := op.run(second, ctx, c.ID); err == nil {
				t.Fatal("second connection bypassed durable transaction history")
			}
			got, err := first.GetClaim(ctx, c.ID)
			if err != nil {
				t.Fatal(err)
			}
			if got.Status != domain.ClaimStatusSending || got.RetryCount != 0 {
				t.Fatalf("mutated status=%s retry=%d", got.Status, got.RetryCount)
			}
		})
	}
}
