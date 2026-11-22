package sqlite

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
)

func TestRecovery1758RejectsInvalidDecimalsGlobally(t *testing.T) {
	for _, tc := range []struct{ name, expr string }{{"negative", "-1"}, {"overflow", "256"}, {"blob", "CAST(x'31' AS BLOB)"}} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			for _, id := range []string{"valid1758", "corrupt1758"} {
				c := testClaim(id)
				c.Status = domain.ClaimStatusReceived
				if _, err := s.CreateClaim(ctx, c); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := s.db.Exec("UPDATE requests SET token_decimals=" + tc.expr + " WHERE id='corrupt1758'"); err != nil {
				t.Fatal(err)
			}
			n, err := s.RecoverReceivedClaims(ctx, 1)
			if err == nil || n != 0 {
				t.Fatalf("corrupt received decimals accepted n=%d err=%v", n, err)
			}
			var count int
			if err := s.db.QueryRow("SELECT COUNT(*) FROM requests WHERE status='received' AND id IN ('valid1758','corrupt1758')").Scan(&count); err != nil {
				t.Fatal(err)
			}
			if count != 2 {
				t.Fatalf("partial recovery despite corruption: %d", count)
			}
		})
	}
}
