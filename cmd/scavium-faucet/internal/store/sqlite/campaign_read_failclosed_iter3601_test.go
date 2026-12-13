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

func TestCampaign3601EmptyFilterValidatesStoredEvidence(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "usage.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := formatTime(time.Now().UTC())
	c := testClaim("campaign-3601-claim")
	_, err = s.db.ExecContext(ctx, `INSERT INTO requests (id,address,token_id,token_symbol,token_type,token_address,token_decimals,amount_wei,status,reason,campaign_id,created_at,updated_at) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)`, c.ID, c.Address.Hex(), c.TokenID, c.TokenSymbol, string(c.TokenType), tokenAddressHex(c.TokenAddress), c.TokenDecimals, "7", string(domain.ClaimStatusQueued), "", "campaign-3601", now, now)
	if err != nil {
		t.Fatal(err)
	}
	check := func() {
		t.Helper()
		u, err := s.CampaignUsage(ctx, "campaign-3601", nil)
		if err != nil || u.ClaimCount != 0 || u.UsedWei.Cmp(big.NewInt(0)) != 0 {
			t.Fatalf("empty filter: %+v %v", u, err)
		}
		v, err := claimAmountWeiForCampaign(ctx, s.db, "campaign-3601", nil)
		if err != nil || v.Sign() != 0 {
			t.Fatalf("internal: %v %v", v, err)
		}
	}
	check()
	for _, tc := range []struct{ column, value, expect string }{{"status", "INVALID_3601", "status"}, {"amount_wei", "-9", "amount"}} {
		original := "7"
		if tc.column == "status" {
			original = string(domain.ClaimStatusQueued)
		}
		if _, err := s.db.ExecContext(ctx, "UPDATE requests SET "+tc.column+"=? WHERE id=?", tc.value, c.ID); err != nil {
			t.Fatal(err)
		}
		if _, err := s.CampaignUsage(ctx, "campaign-3601", nil); err == nil || !strings.Contains(err.Error(), tc.expect) {
			t.Fatalf("public accepted %s: %v", tc.column, err)
		}
		if _, err := claimAmountWeiForCampaign(ctx, s.db, "campaign-3601", nil); err == nil || !strings.Contains(err.Error(), tc.expect) {
			t.Fatalf("internal accepted %s: %v", tc.column, err)
		}
		if _, err := s.db.ExecContext(ctx, "UPDATE requests SET "+tc.column+"=? WHERE id=?", original, c.ID); err != nil {
			t.Fatal(err)
		}
		check()
	}
}

func TestCampaign3602InvalidPersistedOwnerFailsClosed(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "owner.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := formatTime(time.Now().UTC())
	_, err = s.db.ExecContext(ctx, `INSERT INTO campaigns(id,name,token_id,scope,budget_wei,enabled,owner_address,created_at,updated_at) VALUES (?,?,?,?,?,?,?,?,?)`, "campaign-3602", "owner", "token-3602", "public", "10", 0, "", now, now)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetCampaign(ctx, "campaign-3602"); err != nil {
		t.Fatalf("legacy empty owner: %v", err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE campaigns SET owner_address='not-an-address' WHERE id='campaign-3602'`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetCampaign(ctx, "campaign-3602"); err == nil || !strings.Contains(err.Error(), "owner address") {
		t.Fatalf("invalid owner accepted: %v", err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE campaigns SET owner_address='0x1111111111111111111111111111111111111111' WHERE id='campaign-3602'`); err != nil {
		t.Fatal(err)
	}
	if c, err := s.GetCampaign(ctx, "campaign-3602"); err != nil || c.OwnerAddress.Hex() != "0x1111111111111111111111111111111111111111" {
		t.Fatalf("valid owner rejected: %+v %v", c, err)
	}
}
