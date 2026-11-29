package sqlite

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter4107: simultaneous, distinct owner updates must not silently lose their
// audit trail, even though optimistic client-side version tokens remain pending.
func TestOwnerCampaign4107ConcurrentDistinctUpdatesAudited(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	owner := common.HexToAddress("0xabcdef000000000000000000000000000000abcd")
	now := formatTime(time.Now().UTC())
	_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES (?,?,?,'erc20','0x0000000000000000000000000000000000000001',18,'1','0',1,?,'wallet_registration','',?,?)`, "token4107", "TOK", "Token", owner.Hex(), now, now)
	if err != nil {
		t.Fatal(err)
	}
	c := domain.Campaign{ID: "campaign4107", Name: "initial", TokenID: "token4107", Scope: domain.CampaignScopePublic, Enabled: true}
	if _, err = s.CreateOwnerCampaignWithAudit(ctx, owner, c, "owner"); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	outcomes := make(chan error, 2)
	for _, name := range []string{"revision-a", "revision-b"} {
		wg.Add(1)
		go func(name string) {
			defer wg.Done()
			copy := c
			copy.Name = name
			_, e := s.UpdateOwnerCampaignWithAudit(ctx, owner, copy, "owner")
			outcomes <- e
		}(name)
	}
	wg.Wait()
	close(outcomes)
	successes := 0
	for e := range outcomes {
		if e == nil {
			successes++
		}
	}
	var audits int
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target = ? AND action = 'campaign_update'`, c.ID).Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if audits != successes {
		t.Fatalf("successful updates=%d, audits=%d", successes, audits)
	}
	if successes < 1 {
		t.Fatalf("neither update succeeded")
	}
}
