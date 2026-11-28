package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A legacy claim cannot silently disappear from the budget when its only
// accounting timestamp is malformed. Corruption in another token remains scoped.
func TestAccounting3814LegacyCorruptionFailsClosedAndScoped(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	day := time.Date(2026, 11, 27, 0, 0, 0, 0, time.UTC)
	for _, r := range []struct{ id, token, at, amount string }{
		{"legacy-good-3814", "SCV", formatTime(day.Add(time.Hour)), "11"},
		{"legacy-corrupt-3814", "OTHER", "not-a-date", "13"},
	} {
		if _, err := s.db.ExecContext(ctx, `INSERT INTO requests (id,address,token_id,token_symbol,amount_wei,status,created_at,updated_at) VALUES (?,?,?,?,?,?,?,?)`, r.id, "0x1111111111111111111111111111111111111111", r.token, r.token, r.amount, string(domain.ClaimStatusReceived), r.at, r.at); err != nil {
			t.Fatal(err)
		}
	}
	statuses := []domain.ClaimStatus{domain.ClaimStatusReceived}
	got, err := s.DailyClaimAmountWeiForToken(ctx, "SCV", day, day.Add(24*time.Hour), statuses)
	if err != nil || got.Cmp(big.NewInt(11)) != 0 {
		t.Fatalf("valid token amount=%v err=%v", got, err)
	}
	if _, err := s.DailyClaimAmountWeiForToken(ctx, "OTHER", day, day.Add(24*time.Hour), statuses); err == nil {
		t.Fatal("corrupt legacy timestamp accepted")
	}
	if _, err := s.DailyClaimAmountWei(ctx, day, day.Add(24*time.Hour), statuses); err == nil {
		t.Fatal("unscoped budget ignored corrupt legacy timestamp")
	}
}
