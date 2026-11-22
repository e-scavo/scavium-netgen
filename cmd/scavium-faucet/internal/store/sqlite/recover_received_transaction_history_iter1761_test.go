package sqlite

import (
	"context"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter1761: a received claim with durable transaction history must not be
// replayed, even if it is outside LIMIT and has no signed-attempt journal.
func TestRecovery1761RejectsTransactionHistoryGlobally(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, id := range []string{"good1761", "journal1761"} {
		c := testClaim(id)
		c.Status = domain.ClaimStatusReceived
		if _, err := s.CreateClaim(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	// The FK points to a valid claim, but its lifecycle has been corrupted.
	_, err := s.db.ExecContext(ctx, `INSERT INTO transactions (request_id, tx_hash, from_address, to_address, value_wei, status, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		"journal1761", "0x1761", "0x01", "0x02", "1", "sent", "2026-01-01T00:00:00Z", "2026-01-01T00:00:00Z")
	if err != nil {
		t.Fatal(err)
	}
	n, err := s.RecoverReceivedClaims(ctx, 1)
	if n != 0 || err == nil || !strings.Contains(err.Error(), "transaction history") {
		t.Fatalf("n=%d err=%v", n, err)
	}
	for _, id := range []string{"good1761", "journal1761"} {
		c, err := s.GetClaim(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		if c.Status != domain.ClaimStatusReceived {
			t.Fatalf("%s status=%s", id, c.Status)
		}
	}
}
