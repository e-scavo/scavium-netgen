package sqlite

import (
	"context"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// The admin token-registration inventory must sort by actual instant, not
// lexicographic offset or a millisecond-rounded SQLite julianday value.
func TestTokenRegistration1809NanosecondOffsetPagination(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, tc := range []struct{ id, stamp, status string }{
		{"reg1809_z", "2026-11-22T10:00:00.000000003Z", "pending"},
		{"reg1809_a", "2026-11-22T10:00:00.000000001Z", "pending"},
		{"reg1809_b", "2026-11-22T11:00:00.000000002+01:00", "pending"},
		{"reg1809_other", "2026-11-22T12:00:00Z", "rejected"},
	} {
		_, err := s.db.ExecContext(ctx, `INSERT INTO token_registrations
            (id, token_id, symbol, name, token_type, token_address, decimals,
            amount_wei, daily_budget_wei, owner_address, status, reason,
            wallet_challenge_id, remote_ip, fingerprint, created_at, updated_at)
            VALUES (?, ?, 'T', 'Test', 'erc20', '0x0000000000000000000000000000000000000001',
            18, '1', '1', '0x0000000000000000000000000000000000000002', ?, '', '', '', '', ?, ?)`,
			tc.id, tc.id, tc.status, tc.stamp, tc.stamp)
		if err != nil {
			t.Fatal(err)
		}
	}
	for i, id := range []string{"reg1809_z", "reg1809_b", "reg1809_a"} {
		rows, err := s.ListTokenRegistrations(ctx, domain.TokenRegistrationStatus("pending"), 1, i)
		if err != nil {
			t.Fatal(err)
		}
		if len(rows) != 1 || rows[0].ID != id {
			t.Fatalf("page %d: %+v, want %s", i, rows, id)
		}
	}
}
