package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"
)

// Iter1975-1976: payout recovery must reject semantically zero addresses even
// when their SQLite storage class and hexadecimal syntax are valid.
func TestStuckSending1975And1976RejectZeroAddressesOutsidePage(t *testing.T) {
	cases := []struct{ name, column, invalid, repaired, expected string }{
		{"zero ERC20 contract", "token_address", "0x0000000000000000000000000000000000000000", "0x0000000000000000000000000000000000005678", "invalid unsigned sending ERC20 contract address"},
		{"zero recipient", "address", "0x0000000000000000000000000000000000000000", "0x0000000000000000000000000000000000005678", "invalid unsigned sending zero recipient"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			for _, id := range []string{"a-valid", "z-corrupt"} {
				_, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,token_type,token_address,amount_wei,status,created_at,updated_at) VALUES(?, '0x0000000000000000000000000000000000001234', 'erc20', '0x0000000000000000000000000000000000005678', '1', 'sending', '2026-01-01T00:00:00Z', '2026-01-02T00:00:00Z')`, id)
				if err != nil {
					t.Fatal(err)
				}
			}
			_, err := s.db.ExecContext(ctx, `UPDATE requests SET `+tc.column+` = ? WHERE id='z-corrupt'`, tc.invalid)
			if err != nil {
				t.Fatal(err)
			}
			claims, err := s.ListStuckSending(ctx, time.Hour, 1)
			if err == nil || !strings.Contains(err.Error(), tc.expected) || claims != nil {
				t.Fatalf("corrupt inventory accepted: claims=%v err=%v", claims, err)
			}
			_, err = s.db.ExecContext(ctx, `UPDATE requests SET `+tc.column+` = ? WHERE id='z-corrupt'`, tc.repaired)
			if err != nil {
				t.Fatal(err)
			}
			claims, err = s.ListStuckSending(ctx, time.Hour, 1)
			if err != nil || len(claims) != 1 || claims[0].ID != "a-valid" {
				t.Fatalf("repaired inventory rejected: claims=%v err=%v", claims, err)
			}
		})
	}
}
