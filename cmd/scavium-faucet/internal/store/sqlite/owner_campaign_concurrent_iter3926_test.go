package sqlite

import (
	"context"
	"fmt"
	"math/big"
	"sync"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Concurrent owner writes must never leave a campaign without its audit event.
// A busy writer may fail closed; every committed update must have one audit.
func TestOwnerCampaign3926ConcurrentBudgetAuditParity(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	owner := common.HexToAddress("0xabcdef0000000000000000000000000000003926")
	now := formatTime(time.Now().UTC())
	_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES (?,?,?,'erc20','0x0000000000000000000000000000000000000001',18,'1','0',1,?,'wallet_registration','',?,?)`, "token3926", "TOK", "Token", owner.Hex(), now, now)
	if err != nil {
		t.Fatal(err)
	}
	base := domain.Campaign{ID: "campaign3926", Name: "Initial", TokenID: "token3926", Scope: domain.CampaignScopePublic, BudgetWei: big.NewInt(1), Enabled: true}
	if _, err = s.CreateOwnerCampaignWithAudit(ctx, owner, base, owner.Hex()); err != nil {
		t.Fatal(err)
	}
	const workers = 8
	var wg sync.WaitGroup
	results := make(chan error, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			c := base
			c.Name = fmt.Sprintf("Concurrent-%d", i)
			c.BudgetWei = big.NewInt(int64(i + 100))
			_, err := s.UpdateOwnerCampaignWithAudit(ctx, owner, c, owner.Hex())
			results <- err
		}(i)
	}
	wg.Wait()
	close(results)
	successes := 0
	for err := range results {
		if err == nil {
			successes++
		}
	}
	var audits int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target=? AND action='campaign_update'`, base.ID).Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if audits != successes {
		t.Fatalf("committed updates=%d, audits=%d", successes, audits)
	}
	got, err := s.GetCampaign(ctx, base.ID)
	if err != nil {
		t.Fatal(err)
	}
	if successes == 0 {
		if got.Name != "Initial" || got.BudgetWei.Cmp(big.NewInt(1)) != 0 {
			t.Fatalf("failed writes changed campaign: %+v", got)
		}
		return
	}
	if got.Name == "Initial" || got.BudgetWei.Sign() <= 0 {
		t.Fatalf("committed update missing: %+v", got)
	}
}

// Invalid budget mutations must not modify the row or create audit evidence.
func TestOwnerCampaign3927NegativeBudgetRejectedWithoutAudit(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	owner := common.HexToAddress("0xabcdef0000000000000000000000000000003927")
	now := formatTime(time.Now().UTC())
	_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES (?,?,?,'erc20','0x0000000000000000000000000000000000000001',18,'1','0',1,?,'wallet_registration','',?,?)`, "token3927", "TOK", "Token", owner.Hex(), now, now)
	if err != nil {
		t.Fatal(err)
	}
	c := domain.Campaign{ID: "campaign3927", Name: "Original", TokenID: "token3927", Scope: domain.CampaignScopePublic, BudgetWei: big.NewInt(20), Enabled: true}
	if _, err = s.CreateOwnerCampaignWithAudit(ctx, owner, c, owner.Hex()); err != nil {
		t.Fatal(err)
	}
	c.Name = "Invalid"
	c.BudgetWei = big.NewInt(-1)
	if _, err = s.UpdateOwnerCampaignWithAudit(ctx, owner, c, owner.Hex()); err == nil {
		t.Fatal("negative budget accepted")
	}
	got, err := s.GetCampaign(ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "Original" || got.BudgetWei.Cmp(big.NewInt(20)) != 0 {
		t.Fatalf("invalid update persisted: %+v", got)
	}
	var n int
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target=?`, c.ID).Scan(&n); err != nil || n != 1 {
		t.Fatalf("audit=%d err=%v", n, err)
	}
}
