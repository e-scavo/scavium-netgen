package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"sync"
	"testing"
	"time"
)

func TestOwnerCampaign4150ConcurrentHandlesSingleCommitAndReplay(t *testing.T) {
	path := filepath.Join(t.TempDir(), "owner.db")
	first, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	ctx := context.Background()
	owner := common.HexToAddress("0xabcdef000000000000000000000000000000abcd")
	now := formatTime(time.Now().UTC())
	_, err = first.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES (?,?,?,'erc20','0x0000000000000000000000000000000000000001',18,'1','0',1,?,'wallet_registration','',?,?)`, "token4150", "TOK", "Token", owner.Hex(), now, now)
	if err != nil {
		t.Fatal(err)
	}
	c := domain.Campaign{ID: "campaign4150", Name: "original", TokenID: "token4150", Scope: domain.CampaignScopePublic, Enabled: true}
	created, err := first.CreateOwnerCampaignWithAudit(ctx, owner, c, "owner")
	if err != nil {
		t.Fatal(err)
	}
	expected := formatTime(created.UpdatedAt)
	c.Name = "changed"
	stores := []*Store{first, second}
	start := make(chan struct{})
	errs := make([]error, 2)
	var wg sync.WaitGroup
	for i := range stores {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			_, errs[i] = stores[i].UpdateOwnerCampaignWithAuditCASKey(ctx, owner, c, "owner", expected, "request4150")
		}(i)
	}
	close(start)
	wg.Wait()
	// Under SQLite's snapshot rules one competing writer may receive BUSY.
	// Its retry must recover the committed result without another mutation.
	for i := range stores {
		if _, err := stores[i].UpdateOwnerCampaignWithAuditCASKey(ctx, owner, c, "owner", expected, "request4150"); err != nil {
			t.Fatalf("retry handle %d initial=%v retry=%v", i, errs[i], err)
		}
	}
	var audits, ledger int
	if err := first.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='campaign_update' AND target=?`, c.ID).Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if err := first.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM owner_campaign_request_results WHERE owner_address=? AND request_key=?`, owner.Hex(), "request4150").Scan(&ledger); err != nil {
		t.Fatal(err)
	}
	if audits != 1 || ledger != 1 {
		t.Fatalf("audits=%d ledger=%d errors=%v", audits, ledger, errs)
	}
}
