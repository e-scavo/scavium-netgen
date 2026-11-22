package sqlite

import (
	"context"
	"math/big"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"strings"
	"testing"
)

// Iter1764-1765: queued corruption must be rejected globally, not merely
// for the first eligible reservation. A malformed deferred claim must not
// allow another payment to be reserved in the same transaction.
func TestDequeue1764RejectsEVMAndStorageCorruptionGlobally(t *testing.T) {
	over := new(big.Int).Lsh(big.NewInt(1), 256).String()
	cases := []struct {
		name, column string
		value        any
	}{
		{"overflow", "amount_wei", over},
		{"blob-amount", "amount_wei", []byte("7")},
		{"negative-decimals", "token_decimals", -1},
		{"excess-decimals", "token_decimals", 256},
		{"blob-decimals", "token_decimals", []byte("18")},
		{"blob-retries", "retry_count", []byte("0")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			for _, id := range []string{"a-good1764", "z-bad1764"} {
				c := testClaim(id)
				c.Status = domain.ClaimStatusQueued
				if _, err := s.CreateClaim(ctx, c); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := s.db.ExecContext(ctx, "UPDATE requests SET "+tc.column+" = ? WHERE id = ?", tc.value, "z-bad1764"); err != nil {
				t.Fatal(err)
			}
			got, err := s.DequeueBatch(ctx, 1)
			if err == nil || len(got) != 0 {
				t.Fatalf("expected global rejection, got=%v err=%v", got, err)
			}
			if !strings.Contains(err.Error(), "queued") {
				t.Fatalf("unexpected error: %v", err)
			}
			for _, id := range []string{"a-good1764", "z-bad1764"} {
				var status string
				if err := s.db.QueryRowContext(ctx, "SELECT status FROM requests WHERE id=?", id).Scan(&status); err != nil {
					t.Fatal(err)
				}
				if status != string(domain.ClaimStatusQueued) {
					t.Fatalf("%s changed status: %s", id, status)
				}
			}
		})
	}
}

func TestDequeue1765AcceptsMaximumUint256(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	c := testClaim("max1765")
	c.Status = domain.ClaimStatusQueued
	c.AmountWei = new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))
	if _, err := s.CreateClaim(ctx, c); err != nil {
		t.Fatal(err)
	}
	got, err := s.DequeueBatch(ctx, 1)
	if err != nil || len(got) != 1 || got[0].ID != c.ID {
		t.Fatalf("got=%v err=%v", got, err)
	}
}
