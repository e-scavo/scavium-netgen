package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A legacy record has no approval timestamp. The compatibility timestamp is
// creation time; a nanosecond boundary must not shift budget consumption.
func TestAccounting3813LegacyWindowNanosecondBoundary(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	day := time.Date(2026, 11, 27, 0, 0, 0, 0, time.UTC)
	records := []struct {
		id     string
		at     time.Time
		amount string
	}{
		{"legacy-before-3813", day.Add(-time.Nanosecond), "2"},
		{"legacy-start-3813", day, "3"},
		{"legacy-end-before-3813", day.Add(24*time.Hour - time.Nanosecond), "5"},
		{"legacy-end-3813", day.Add(24 * time.Hour), "7"},
	}
	for _, r := range records {
		at := formatTime(r.at)
		if _, err := s.db.ExecContext(ctx, `INSERT INTO requests (id,address,token_id,token_symbol,amount_wei,status,created_at,updated_at) VALUES (?,?,?,?,?,?,?,?)`, r.id, "0x1111111111111111111111111111111111111111", "SCV", "SCV", r.amount, string(domain.ClaimStatusReceived), at, at); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.DailyClaimAmountWeiForToken(ctx, "SCV", day, day.Add(24*time.Hour), []domain.ClaimStatus{domain.ClaimStatusReceived})
	if err != nil || got.Cmp(big.NewInt(8)) != 0 {
		t.Fatalf("legacy day amount=%v want=8 err=%v", got, err)
	}
	got, err = s.DailyClaimAmountWeiForToken(ctx, "SCV", day.Add(24*time.Hour), day.Add(48*time.Hour), []domain.ClaimStatus{domain.ClaimStatusReceived})
	if err != nil || got.Cmp(big.NewInt(7)) != 0 {
		t.Fatalf("next day amount=%v want=7 err=%v", got, err)
	}
}
