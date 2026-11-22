package sqlite

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"strings"
	"testing"
)

// Iter1762: a queued claim with a transaction journal cannot be reserved
// again, even if another healthy claim would otherwise be selected first.
func TestDequeue1762RejectsTransactionHistoryGlobally(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, id := range []string{"good1762", "journal1762"} {
		c := testClaim(id)
		c.Status = domain.ClaimStatusQueued
		if _, err := s.CreateClaim(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO transactions (request_id, tx_hash, from_address, to_address, value_wei, status, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		"journal1762", "0x1762", "0x01", "0x02", "1", "sent", "2026-01-01T00:00:00Z", "2026-01-01T00:00:00Z")
	if err != nil {
		t.Fatal(err)
	}
	claims, err := s.DequeueBatch(ctx, 1)
	if len(claims) != 0 || err == nil || !strings.Contains(err.Error(), "transaction history") {
		t.Fatalf("claims=%v err=%v", claims, err)
	}
	for _, id := range []string{"good1762", "journal1762"} {
		c, err := s.GetClaim(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		if c.Status != domain.ClaimStatusQueued {
			t.Fatalf("%s status=%s", id, c.Status)
		}
	}
}
