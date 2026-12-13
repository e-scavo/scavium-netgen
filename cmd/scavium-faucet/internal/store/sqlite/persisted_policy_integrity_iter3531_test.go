package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestPersistedClaim3531RejectsCorruptAmountAndStatus(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "claim.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	claim := testClaim("persisted-3531")
	claim.AmountWei = big.NewInt(9)
	claim.CreatedAt = now
	claim.UpdatedAt = now
	_, err = s.db.ExecContext(ctx, `INSERT INTO requests (id,address,token_id,token_symbol,token_type,token_address,token_decimals,amount_wei,status,reason,created_at,updated_at) VALUES (?,?,?,?,?,?,?,?,?,?,?,?)`, claim.ID, claim.Address.Hex(), claim.TokenID, claim.TokenSymbol, string(claim.TokenType), tokenAddressHex(claim.TokenAddress), claim.TokenDecimals, "9", string(domain.ClaimStatusQueued), "", formatTime(now), formatTime(now))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, field string
		value       any
	}{{"negative", "amount_wei", "-9"}, {"leading-zero", "amount_wei", "009"}, {"plus", "amount_wei", "+9"}, {"invalid-status", "status", "not-a-state"}} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := s.db.ExecContext(ctx, "UPDATE requests SET "+tc.field+"=? WHERE id=?", tc.value, claim.ID); err != nil {
				t.Fatal(err)
			}
			if _, err := s.GetClaim(ctx, claim.ID); err == nil {
				t.Fatal("corrupt persisted claim accepted")
			}
			if _, err := s.db.ExecContext(ctx, "UPDATE requests SET amount_wei='9',status='queued' WHERE id=?", claim.ID); err != nil {
				t.Fatal(err)
			}
		})
	}
	got, err := s.GetClaim(ctx, claim.ID)
	if err != nil || got.AmountWei.Cmp(big.NewInt(9)) != 0 {
		t.Fatalf("restored claim: %v %v", got.AmountWei, err)
	}
}

func TestPersistedCampaign3532RejectsCorruptBudget(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "campaign.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := formatTime(time.Now().UTC())
	_, err = s.db.ExecContext(ctx, `INSERT INTO campaigns (id,name,token_id,scope,budget_wei,enabled,owner_address,created_at,updated_at) VALUES ('policy-3532','policy','native','public','9',0,'',?,?)`, now, now)
	if err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{"-9", "009", "+9"} {
		if _, err := s.db.ExecContext(ctx, "UPDATE campaigns SET budget_wei=? WHERE id='policy-3532'", value); err != nil {
			t.Fatal(err)
		}
		if _, err := s.GetCampaign(ctx, "policy-3532"); err == nil {
			t.Fatalf("corrupt campaign budget %q accepted", value)
		}
	}
	if _, err := s.db.ExecContext(ctx, "UPDATE campaigns SET budget_wei='9' WHERE id='policy-3532'"); err != nil {
		t.Fatal(err)
	}
	got, err := s.GetCampaign(ctx, "policy-3532")
	if err != nil || got.BudgetWei.Cmp(big.NewInt(9)) != 0 {
		t.Fatalf("restored campaign: %v %v", got.BudgetWei, err)
	}
}
