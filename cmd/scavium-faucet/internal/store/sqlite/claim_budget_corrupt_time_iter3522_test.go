package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Invalid timestamps must not silently disappear from the accounting query.
// A NULL unixepoch() previously omitted these rows before Go could validate them.
func TestClaim3522MalformedTimestampFailsClosed(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "bad-time.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC().Truncate(time.Second)
	c := testClaim("bad-time-3522")
	c.TokenID = "native"
	c.AmountWei = big.NewInt(3)
	c.CreatedAt = now
	c.UpdatedAt = now
	_, err = s.db.ExecContext(ctx, `INSERT INTO requests (id,address,token_id,token_symbol,token_type,token_address,token_decimals,amount_wei,status,reason,created_at,updated_at) VALUES (?,?,?,?,?,?,?,?,?,?,?,?)`, c.ID, c.Address.Hex(), c.TokenID, c.TokenSymbol, string(c.TokenType), tokenAddressHex(c.TokenAddress), c.TokenDecimals, "3", string(domain.ClaimStatusQueued), "", formatTime(now), formatTime(now))
	if err != nil {
		t.Fatal(err)
	}
	start, end := now.Add(-time.Hour), now.Add(time.Hour)
	used, err := s.DailyClaimAmountWeiForToken(ctx, "native", start, end, []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err != nil || used.Cmp(big.NewInt(3)) != 0 {
		t.Fatalf("valid: %v %v", used, err)
	}
	for _, invalid := range []string{"not-a-date", "2026-99-99T00:00:00Z"} {
		if _, err := s.db.ExecContext(ctx, `UPDATE requests SET created_at=? WHERE id=?`, invalid, c.ID); err != nil {
			t.Fatal(err)
		}
		_, err = s.DailyClaimAmountWeiForToken(ctx, "native", start, end, []domain.ClaimStatus{domain.ClaimStatusQueued})
		if err == nil || !strings.Contains(err.Error(), "timestamp") {
			t.Fatalf("invalid %q accepted: %v", invalid, err)
		}
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET created_at=? WHERE id=?`, formatTime(now), c.ID); err != nil {
		t.Fatal(err)
	}
	used, err = s.DailyClaimAmountWeiForToken(ctx, "native", start, end, []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err != nil || used.Cmp(big.NewInt(3)) != 0 {
		t.Fatalf("restored: %v %v", used, err)
	}
}

// A corrupt timestamp from another token or an uncounted status must not
// prevent the selected token/status budget from being evaluated.
func TestClaim3523MalformedTimestampRespectsScope(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "scoped-time.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC().Truncate(time.Second)
	for _, tc := range []struct {
		id, token string
		status    domain.ClaimStatus
	}{
		{"good-3523", "native", domain.ClaimStatusQueued},
		{"other-token-3523", "other", domain.ClaimStatusQueued},
		{"other-status-3523", "native", domain.ClaimStatusFailed},
	} {
		c := testClaim(tc.id)
		c.TokenID = tc.token
		c.CreatedAt = now
		c.UpdatedAt = now
		created := formatTime(now)
		if tc.id != "good-3523" {
			created = "invalid-timestamp"
		}
		_, err = s.db.ExecContext(ctx, `INSERT INTO requests (id,address,token_id,token_symbol,token_type,token_address,token_decimals,amount_wei,status,reason,created_at,updated_at) VALUES (?,?,?,?,?,?,?,?,?,?,?,?)`, c.ID, c.Address.Hex(), c.TokenID, c.TokenSymbol, string(c.TokenType), tokenAddressHex(c.TokenAddress), c.TokenDecimals, "3", string(tc.status), "", created, formatTime(now))
		if err != nil {
			t.Fatal(err)
		}
	}
	used, err := s.DailyClaimAmountWeiForToken(ctx, "native", now.Add(-time.Hour), now.Add(time.Hour), []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err != nil || used.Cmp(big.NewInt(3)) != 0 {
		t.Fatalf("scoped usage: %v %v", used, err)
	}
}

// Iter3525: SQL AND binds more tightly than OR. Both valid and malformed
// timestamp candidates must be restricted by token and accounting status.
func TestClaim3525ValidTimestampRespectsScope(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "valid-scope.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC().Truncate(time.Second)
	for _, tc := range []struct {
		id, token string
		status    domain.ClaimStatus
	}{
		{"included-3525", "native", domain.ClaimStatusQueued},
		{"other-token-3525", "other", domain.ClaimStatusQueued},
		{"other-status-3525", "native", domain.ClaimStatusFailed},
	} {
		c := testClaim(tc.id)
		_, err := s.db.ExecContext(ctx, `INSERT INTO requests (id,address,token_id,token_symbol,token_type,token_address,token_decimals,amount_wei,status,reason,created_at,updated_at) VALUES (?,?,?,?,?,?,?,?,?,?,?,?)`, c.ID, c.Address.Hex(), tc.token, c.TokenSymbol, string(c.TokenType), tokenAddressHex(c.TokenAddress), c.TokenDecimals, "3", string(tc.status), "", formatTime(now), formatTime(now))
		if err != nil {
			t.Fatal(err)
		}
	}
	start, end := now.Add(-time.Hour), now.Add(time.Hour)
	for _, tc := range []struct {
		token string
		want  int64
	}{{"native", 3}, {"other", 3}} {
		got, err := s.DailyClaimAmountWeiForToken(ctx, tc.token, start, end, []domain.ClaimStatus{domain.ClaimStatusQueued})
		if err != nil || got.Cmp(big.NewInt(tc.want)) != 0 {
			t.Fatalf("token=%s used=%v err=%v", tc.token, got, err)
		}
	}
}

// Iter3526: an invalid accounting interval cannot be represented as zero usage.
func TestClaim3526InvalidAccountingWindowFailsClosed(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "invalid-window.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	for _, bounds := range [][2]time.Time{{time.Time{}, now}, {now, time.Time{}}, {now, now}, {now.Add(time.Hour), now}} {
		if _, err := s.DailyClaimAmountWeiForToken(ctx, "native", bounds[0], bounds[1], []domain.ClaimStatus{domain.ClaimStatusQueued}); err == nil || !strings.Contains(err.Error(), "window") {
			t.Fatalf("bounds=%v accepted: %v", bounds, err)
		}
	}
}
