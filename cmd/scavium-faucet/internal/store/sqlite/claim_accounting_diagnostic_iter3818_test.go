package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Invalid persisted accounting evidence must identify the offending claim
// without requiring an operator to manually inspect every historical row.
func TestAccounting3818CorruptHistoricalEvidenceIdentifiesClaim(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	start := time.Date(2026, 11, 28, 0, 0, 0, 0, time.UTC)
	for _, tc := range []struct{ id, at, amount string }{
		{"historical-bad-time-3818", "invalid-date", "5"},
		{"historical-bad-amount-3818", formatTime(start.Add(time.Hour)), "invalid-amount"},
	} {
		if _, err := s.db.ExecContext(ctx, `INSERT INTO requests (id,address,token_id,token_symbol,amount_wei,status,created_at,updated_at) VALUES (?,?,?,?,?,?,?,?)`, tc.id, "0x1111111111111111111111111111111111111111", tc.id, tc.id, tc.amount, string(domain.ClaimStatusReceived), tc.at, tc.at); err != nil {
			t.Fatal(err)
		}
		_, err := s.DailyClaimAmountWeiForToken(ctx, tc.id, start, start.Add(24*time.Hour), []domain.ClaimStatus{domain.ClaimStatusReceived})
		if err == nil || !strings.Contains(err.Error(), tc.id) {
			t.Fatalf("claim %q: missing diagnostic identity: %v", tc.id, err)
		}
	}
}
