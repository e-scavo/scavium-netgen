package sqlite

import (
	"context"
	"math/big"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter1754-1755: the complete received inventory is a payout authorization
// boundary. A corrupt row outside LIMIT must abort the whole transaction.
func TestRecovery1754RejectsStorageAndEVMOverflowAtomically(t *testing.T) {
	overflow := new(big.Int).Lsh(big.NewInt(1), 256).String()
	cases := []struct {
		name   string
		column string
		value  any
		want   string
	}{
		{"overflow", "amount_wei", overflow, "amount"},
		{"blob_amount", "amount_wei", []byte("1"), "storage types"},
		{"blob_retry", "retry_count", []byte("0"), "storage types"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			for _, id := range []string{"valid1754", "corrupt1754"} {
				c := testClaim(id)
				c.Status = domain.ClaimStatusReceived
				if _, err := s.CreateClaim(ctx, c); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := s.db.ExecContext(ctx, "UPDATE requests SET "+tc.column+"=? WHERE id='corrupt1754'", tc.value); err != nil {
				t.Fatal(err)
			}
			n, err := s.RecoverReceivedClaims(ctx, 1)
			if n != 0 || err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("n=%d err=%v", n, err)
			}
			for _, id := range []string{"valid1754", "corrupt1754"} {
				var status string
				if err := s.db.QueryRowContext(ctx, "SELECT status FROM requests WHERE id=?", id).Scan(&status); err != nil {
					t.Fatal(err)
				}
				if status != string(domain.ClaimStatusReceived) {
					t.Fatalf("%s status=%s", id, status)
				}
			}
		})
	}
}

func TestRecovery1755AcceptsMaximumUint256(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	c := testClaim("max1755")
	c.Status = domain.ClaimStatusReceived
	c.AmountWei = new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))
	if _, err := s.CreateClaim(ctx, c); err != nil {
		t.Fatal(err)
	}
	n, err := s.RecoverReceivedClaims(ctx, 1)
	if err != nil || n != 1 {
		t.Fatalf("n=%d err=%v", n, err)
	}
}
