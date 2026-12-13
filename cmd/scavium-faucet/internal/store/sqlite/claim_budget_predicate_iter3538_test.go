package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Invalid timestamps in another token or excluded status must not contaminate
// the selected accounting scope, even when SQLite unixepoch() returns NULL.
func TestClaim3538MalformedTimestampPredicateScope(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "scope.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC().Truncate(time.Second)
	insert := func(id, token, status, created string) {
		t.Helper()
		c := testClaim(id)
		_, e := s.db.ExecContext(ctx, `INSERT INTO requests (id,address,token_id,token_symbol,token_type,token_address,token_decimals,amount_wei,status,reason,created_at,updated_at) VALUES (?,?,?,?,?,?,?,?,?,?,?,?)`, id, c.Address.Hex(), token, c.TokenSymbol, string(c.TokenType), tokenAddressHex(c.TokenAddress), c.TokenDecimals, "3", status, "", created, formatTime(now))
		if e != nil {
			t.Fatal(e)
		}
	}
	insert("valid-3538", "native", string(domain.ClaimStatusQueued), formatTime(now))
	insert("other-token-3538", "other", string(domain.ClaimStatusQueued), "invalid-timestamp")
	insert("other-status-3538", "native", string(domain.ClaimStatusFailed), "invalid-timestamp")
	start, end := now.Add(-time.Hour), now.Add(time.Hour)
	statuses := []domain.ClaimStatus{domain.ClaimStatusQueued}
	used, err := s.DailyClaimAmountWeiForToken(ctx, "native", start, end, statuses)
	if err != nil || used.Cmp(big.NewInt(3)) != 0 {
		t.Fatalf("filtered usage=%v err=%v", used, err)
	}
	// The invalid record becomes relevant once its token is included.
	if _, err := s.DailyClaimAmountWeiForToken(ctx, "other", start, end, statuses); err == nil {
		t.Fatal("malformed timestamp for selected token was ignored")
	}
}
