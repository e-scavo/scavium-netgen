package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A legacy claim has no independently reconstructible approval instant.
// Its creation timestamp is the documented fallback and must retain the
// exact half-open accounting-window boundary, including fractional seconds.
func TestAccounting3727LegacyFallbackExactWindowBoundary(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	start := time.Date(2026, 11, 28, 12, 0, 0, 123456789, time.UTC)
	end := start.Add(time.Hour)
	samples := []struct {
		id     string
		at     time.Time
		amount int64
	}{
		{"legacy-before-3727", start.Add(-time.Nanosecond), 1},
		{"legacy-start-3727", start, 2},
		{"legacy-middle-3727", start.Add(30 * time.Minute), 4},
		{"legacy-end-3727", end, 8},
		{"legacy-after-3727", end.Add(time.Nanosecond), 16},
	}
	for _, tc := range samples {
		_, err := s.db.ExecContext(ctx, `INSERT INTO requests (id,address,token_id,token_symbol,amount_wei,status,created_at,updated_at) VALUES (?,?,?,?,?,?,?,?)`, tc.id, "0x1111111111111111111111111111111111111111", "SCV", "SCV", big.NewInt(tc.amount).String(), string(domain.ClaimStatusReceived), formatTime(tc.at), formatTime(tc.at))
		if err != nil {
			t.Fatalf("insert %s: %v", tc.id, err)
		}
	}
	got, err := s.DailyClaimAmountWeiForToken(ctx, "SCV", start, end, []domain.ClaimStatus{domain.ClaimStatusReceived})
	if err != nil {
		t.Fatal(err)
	}
	if got.Cmp(big.NewInt(6)) != 0 {
		t.Fatalf("legacy half-open accounting: got %s want 6", got)
	}
}

// Invalid legacy evidence must never be treated as zero usage merely because
// SQLite cannot place it inside the requested interval.
func TestAccounting3728InvalidLegacyTimestampFailsClosed(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	start := time.Date(2026, 11, 28, 0, 0, 0, 0, time.UTC)
	_, err := s.db.ExecContext(ctx, `INSERT INTO requests (id,address,token_id,token_symbol,amount_wei,status,created_at,updated_at) VALUES (?,?,?,?,?,?,?,?)`, "legacy-invalid-3728", "0x1111111111111111111111111111111111111111", "SCV", "SCV", "3", string(domain.ClaimStatusReceived), "invalid-legacy-date", "invalid-legacy-date")
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.DailyClaimAmountWeiForToken(ctx, "SCV", start, start.Add(24*time.Hour), []domain.ClaimStatus{domain.ClaimStatusReceived})
	if err == nil {
		t.Fatal("malformed legacy timestamp was silently excluded")
	}
}

// The legacy fallback is scoped to the requested token, even when another
// token has historical rows with an overlapping accounting window.
func TestAccounting3729LegacyFallbackTokenIsolation(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	start := time.Date(2026, 11, 28, 0, 0, 0, 0, time.UTC)
	for _, tc := range []struct{ id, token, amount string }{{"legacy-scv-3729", "SCV", "3"}, {"legacy-other-3729", "OTHER", "7"}} {
		_, err := s.db.ExecContext(ctx, `INSERT INTO requests (id,address,token_id,token_symbol,amount_wei,status,created_at,updated_at) VALUES (?,?,?,?,?,?,?,?)`, tc.id, "0x1111111111111111111111111111111111111111", tc.token, tc.token, tc.amount, string(domain.ClaimStatusReceived), formatTime(start.Add(time.Hour)), formatTime(start.Add(time.Hour)))
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		token string
		want  int64
	}{{"SCV", 3}, {"OTHER", 7}} {
		got, err := s.DailyClaimAmountWeiForToken(ctx, tc.token, start, start.Add(24*time.Hour), []domain.ClaimStatus{domain.ClaimStatusReceived})
		if err != nil {
			t.Fatal(err)
		}
		if got.Cmp(big.NewInt(tc.want)) != 0 {
			t.Fatalf("token %s: got %s want %d", tc.token, got, tc.want)
		}
	}
}
