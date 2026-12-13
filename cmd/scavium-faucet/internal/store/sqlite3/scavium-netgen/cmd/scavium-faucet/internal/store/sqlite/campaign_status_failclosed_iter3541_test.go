package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"strings"
	"testing"
	"time"
)

func TestCampaign3541UnknownPersistedStatusFailsClosed(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "campaign-status.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	c := testClaim("campaign-status-3541")
	_, err = s.db.ExecContext(ctx, `INSERT INTO requests (id,address,token_id,token_symbol,token_type,token_address,token_decimals,amount_wei,status,reason,campaign_id,created_at,updated_at) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)`, c.ID, c.Address.Hex(), c.TokenID, c.TokenSymbol, string(c.TokenType), tokenAddressHex(c.TokenAddress), c.TokenDecimals, "7", string(domain.ClaimStatusQueued), "", "campaign-3541", formatTime(now), formatTime(now))
	if err != nil {
		t.Fatal(err)
	}
	statuses := []domain.ClaimStatus{domain.ClaimStatusQueued}
	check := func(want int64) {
		t.Helper()
		used, err := claimAmountWeiForCampaign(ctx, s.db, "campaign-3541", statuses)
		if err != nil || used.Cmp(big.NewInt(want)) != 0 {
			t.Fatalf("internal usage=%v err=%v", used, err)
		}
		public, err := s.CampaignUsage(ctx, "campaign-3541", statuses)
		if err != nil || public.UsedWei.Cmp(big.NewInt(want)) != 0 || public.ClaimCount != 1 {
			t.Fatalf("public usage=%+v err=%v", public, err)
		}
	}
	check(7)
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET status=? WHERE id=?`, "UNKNOWN_STATE", c.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := claimAmountWeiForCampaign(ctx, s.db, "campaign-3541", statuses); err == nil || !strings.Contains(err.Error(), "status") {
		t.Fatalf("internal corruption ignored: %v", err)
	}
	if _, err := s.CampaignUsage(ctx, "campaign-3541", statuses); err == nil || !strings.Contains(err.Error(), "status") {
		t.Fatalf("public corruption ignored: %v", err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET status=? WHERE id=?`, string(domain.ClaimStatusQueued), c.ID); err != nil {
		t.Fatal(err)
	}
	check(7)
}

// A valid but excluded status remains excluded, while an invalid status must
// not be excluded silently even when another counted row exists.
func TestCampaign3542ExcludedAndCorruptStatuses(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "campaign-excluded.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	for _, tc := range []struct {
		id     string
		status domain.ClaimStatus
		amount string
	}{{"queued-3542", domain.ClaimStatusQueued, "5"}, {"failed-3542", domain.ClaimStatusFailed, "100"}} {
		c := testClaim(tc.id)
		_, err = s.db.ExecContext(ctx, `INSERT INTO requests (id,address,token_id,token_symbol,token_type,token_address,token_decimals,amount_wei,status,reason,campaign_id,created_at,updated_at) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)`, c.ID, c.Address.Hex(), c.TokenID, c.TokenSymbol, string(c.TokenType), tokenAddressHex(c.TokenAddress), c.TokenDecimals, tc.amount, string(tc.status), "", "campaign-3542", formatTime(now), formatTime(now))
		if err != nil {
			t.Fatal(err)
		}
	}
	statuses := []domain.ClaimStatus{domain.ClaimStatusQueued}
	assertUsage := func() {
		t.Helper()
		used, err := claimAmountWeiForCampaign(ctx, s.db, "campaign-3542", statuses)
		if err != nil || used.Cmp(big.NewInt(5)) != 0 {
			t.Fatalf("filtered sum %v %v", used, err)
		}
		u, err := s.CampaignUsage(ctx, "campaign-3542", statuses)
		if err != nil || u.ClaimCount != 1 || u.UsedWei.Cmp(big.NewInt(5)) != 0 {
			t.Fatalf("filtered public %+v %v", u, err)
		}
	}
	assertUsage()
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET status='unknown' WHERE id='failed-3542'`); err != nil {
		t.Fatal(err)
	}
	if _, err := claimAmountWeiForCampaign(ctx, s.db, "campaign-3542", statuses); err == nil {
		t.Fatal("unknown status omitted by approval")
	}
	if _, err := s.CampaignUsage(ctx, "campaign-3542", statuses); err == nil {
		t.Fatal("unknown status omitted by public usage")
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET status=? WHERE id='failed-3542'`, string(domain.ClaimStatusFailed)); err != nil {
		t.Fatal(err)
	}
	assertUsage()
}
