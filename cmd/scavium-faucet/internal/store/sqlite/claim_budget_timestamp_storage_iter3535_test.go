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

// A BLOB containing a syntactically valid timestamp must not be accepted as
// immutable accounting evidence: SQLite affinity alone does not guarantee TEXT.
func TestClaim3535TimestampStorageClassFailsClosed(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "timestamp-class.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC().Truncate(time.Second)
	c := testClaim("timestamp-class-3535")
	_, err = s.db.ExecContext(ctx, `INSERT INTO requests (id,address,token_id,token_symbol,token_type,token_address,token_decimals,amount_wei,status,reason,created_at,updated_at) VALUES (?,?,?,?,?,?,?,?,?,?,?,?)`, c.ID, c.Address.Hex(), "native", c.TokenSymbol, string(c.TokenType), tokenAddressHex(c.TokenAddress), c.TokenDecimals, "3", string(domain.ClaimStatusQueued), "", formatTime(now), formatTime(now))
	if err != nil {
		t.Fatal(err)
	}
	start, end := now.Add(-time.Hour), now.Add(time.Hour)
	statuses := []domain.ClaimStatus{domain.ClaimStatusQueued}
	for _, storage := range []any{[]byte(formatTime(now)), []byte("not-a-timestamp")} {
		if _, err := s.db.ExecContext(ctx, `UPDATE requests SET created_at=? WHERE id=?`, storage, c.ID); err != nil {
			t.Fatal(err)
		}
		if _, err := s.DailyClaimAmountWeiForToken(ctx, "native", start, end, statuses); err == nil || !strings.Contains(err.Error(), "timestamp") {
			t.Fatalf("storage=%T accepted: %v", storage, err)
		}
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET created_at=? WHERE id=?`, formatTime(now), c.ID); err != nil {
		t.Fatal(err)
	}
	used, err := s.DailyClaimAmountWeiForToken(ctx, "native", start, end, statuses)
	if err != nil || used.Cmp(big.NewInt(3)) != 0 {
		t.Fatalf("restored usage=%v err=%v", used, err)
	}
}
