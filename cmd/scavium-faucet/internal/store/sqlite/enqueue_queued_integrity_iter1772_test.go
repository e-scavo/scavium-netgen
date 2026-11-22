package sqlite

import (
	"context"
	"math/big"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A queued replay is not a license to acknowledge corrupt payout evidence.
// The same durable evidence constraints apply before a successful idempotent return.
func TestEnqueue1772RejectsCorruptQueuedReplay(t *testing.T) {
	over := new(big.Int).Lsh(big.NewInt(1), 256).String()
	cases := []struct {
		name, column string
		value        any
	}{
		{"oversized_amount", "amount_wei", over},
		{"blob_amount", "amount_wei", []byte("1")},
		{"negative_decimals", "token_decimals", -1},
		{"large_decimals", "token_decimals", 256},
		{"blob_decimals", "token_decimals", []byte("18")},
		{"blob_retries", "retry_count", []byte("0")},
		{"negative_retries", "retry_count", -1},
		{"future_created", "created_at", "2999-01-01T00:00:00Z"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			c := testClaim("enqueue-queued-1772")
			c.Status = domain.ClaimStatusQueued
			if _, err := s.CreateClaim(ctx, c); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, "UPDATE requests SET "+tc.column+"=? WHERE id=?", tc.value, c.ID); err != nil {
				t.Fatal(err)
			}
			if err := s.Enqueue(ctx, c.ID); err == nil {
				t.Fatal("corrupt queued replay accepted")
			}
			var status string
			if err := s.db.QueryRowContext(ctx, "SELECT status FROM requests WHERE id=?", c.ID).Scan(&status); err != nil {
				t.Fatal(err)
			}
			if status != "queued" {
				t.Fatalf("status=%s", status)
			}
		})
	}
}

func TestEnqueue1773ValidQueuedReplayRemainsIdempotent(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	c := testClaim("enqueue-valid-1773")
	c.Status = domain.ClaimStatusQueued
	if _, err := s.CreateClaim(ctx, c); err != nil {
		t.Fatal(err)
	}
	if err := s.Enqueue(ctx, c.ID); err != nil {
		t.Fatalf("first replay: %v", err)
	}
	if err := s.Enqueue(ctx, c.ID); err != nil {
		t.Fatalf("second replay: %v", err)
	}
	got, err := s.GetClaim(ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != domain.ClaimStatusQueued {
		t.Fatalf("status=%s", got.Status)
	}
}
