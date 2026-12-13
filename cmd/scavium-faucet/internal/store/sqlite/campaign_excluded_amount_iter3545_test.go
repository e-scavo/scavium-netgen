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

func TestCampaign3545ExcludedCorruptAmountFailsClosed(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "excluded-corrupt.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := formatTime(time.Now().UTC())
	for _, tc := range []struct {
		id     string
		status domain.ClaimStatus
		amount string
	}{{"included-3545", domain.ClaimStatusQueued, "7"}, {"excluded-3545", domain.ClaimStatusFailed, "11"}} {
		c := testClaim(tc.id)
		_, err = s.db.ExecContext(ctx, `INSERT INTO requests (id,address,token_id,token_symbol,token_type,token_address,token_decimals,amount_wei,status,reason,campaign_id,created_at,updated_at) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)`, c.ID, c.Address.Hex(), c.TokenID, c.TokenSymbol, string(c.TokenType), tokenAddressHex(c.TokenAddress), c.TokenDecimals, tc.amount, string(tc.status), "", "campaign-3545", now, now)
		if err != nil {
			t.Fatal(err)
		}
	}
	statuses := []domain.ClaimStatus{domain.ClaimStatusQueued}
	assertValid := func() {
		t.Helper()
		used, err := claimAmountWeiForCampaign(ctx, s.db, "campaign-3545", statuses)
		if err != nil || used.Cmp(big.NewInt(7)) != 0 {
			t.Fatalf("internal %v %v", used, err)
		}
		public, err := s.CampaignUsage(ctx, "campaign-3545", statuses)
		if err != nil || public.ClaimCount != 1 || public.UsedWei.Cmp(big.NewInt(7)) != 0 {
			t.Fatalf("public %+v %v", public, err)
		}
	}
	assertValid()
	for _, bad := range []any{"-1", "01", []byte("11"), "invalid"} {
		if _, err := s.db.ExecContext(ctx, `UPDATE requests SET amount_wei=? WHERE id='excluded-3545'`, bad); err != nil {
			t.Fatal(err)
		}
		if _, err := claimAmountWeiForCampaign(ctx, s.db, "campaign-3545", statuses); err == nil || !strings.Contains(err.Error(), "amount") {
			t.Fatalf("internal ignored %v: %v", bad, err)
		}
		if _, err := s.CampaignUsage(ctx, "campaign-3545", statuses); err == nil || !strings.Contains(err.Error(), "amount") {
			t.Fatalf("public ignored %v: %v", bad, err)
		}
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET amount_wei='11' WHERE id='excluded-3545'`); err != nil {
		t.Fatal(err)
	}
	assertValid()
}
