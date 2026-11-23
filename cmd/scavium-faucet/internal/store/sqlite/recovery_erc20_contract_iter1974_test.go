package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"
)

// Iter1974: an invalid ERC20 contract must never be silently converted to
// common.Address{} by scanClaim and released for a new payout attempt.
func TestStuckSending1974RejectsMalformedERC20ContractOutsidePage(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, id := range []string{"a-valid", "z-malformed"} {
		if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,token_type,token_address,amount_wei,status,created_at,updated_at) VALUES(?, '0x0000000000000000000000000000000000001234','erc20','0x0000000000000000000000000000000000005678','1','sending','2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`, id); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET token_address='not-a-contract' WHERE id='z-malformed'`); err != nil {
		t.Fatal(err)
	}
	claims, err := s.ListStuckSending(ctx, time.Hour, 1)
	if err == nil || !strings.Contains(err.Error(), "invalid unsigned sending ERC20 contract address") || claims != nil {
		t.Fatalf("invalid ERC20 contract accepted: %v %v", claims, err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET token_address='0x0000000000000000000000000000000000005678' WHERE id='z-malformed'`); err != nil {
		t.Fatal(err)
	}
	claims, err = s.ListStuckSending(ctx, time.Hour, 1)
	if err != nil || len(claims) != 1 || claims[0].ID != "a-valid" {
		t.Fatalf("repaired ERC20 contract rejected: %v %v", claims, err)
	}
}
