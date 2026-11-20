package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestStuckSending1056RejectsMalformedUnsignedReservationsAcrossHandles(t *testing.T) {
	for _, tc := range []struct{ name, column, value string }{
		{"zero amount", "amount_wei", "0"},
		{"negative amount", "amount_wei", "-5"},
		{"negative retries", "retry_count", "-1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			for _, id := range []string{"valid-1056", "corrupt-1056"} {
				c := testClaim(id)
				c.Status = domain.ClaimStatusQueued
				if _, err := s.CreateClaim(ctx, c); err != nil {
					t.Fatal(err)
				}
				if _, err := s.db.ExecContext(ctx, `UPDATE requests SET status='sending', updated_at=? WHERE id=?`, formatTime(time.Now().UTC().Add(-time.Hour)), id); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE requests SET `+tc.column+`=? WHERE id='corrupt-1056'`, tc.value); err != nil {
				t.Fatal(err)
			}
			var path string
			if err := s.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
				t.Fatal(err)
			}
			other, err := Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer other.Close()
			got, err := other.ListStuckSending(ctx, 5*time.Minute, 1)
			if err == nil || !strings.Contains(err.Error(), "invalid unsigned sending reservation") || len(got) != 0 {
				t.Fatalf("expected fail closed, got=%v err=%v", got, err)
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE requests SET `+tc.column+`=? WHERE id='corrupt-1056'`, map[string]string{"amount_wei": "100", "retry_count": "0"}[tc.column]); err != nil {
				t.Fatal(err)
			}
			got, err = other.ListStuckSending(ctx, 5*time.Minute, 2)
			if err != nil || len(got) != 2 {
				t.Fatalf("expected recovery after repair, got=%v err=%v", got, err)
			}
		})
	}
}
