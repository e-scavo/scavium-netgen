package sqlite

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A child uses a separate OS process, SQLite connection and Go runtime.
func TestOwnerCampaign4152RequestKeyAcrossProcesses(t *testing.T) {
	if os.Getenv("SCAVIUM_4152_CHILD") == "1" {
		path := os.Getenv("SCAVIUM_4152_DB")
		store, err := Open(path)
		if err != nil {
			t.Fatal(err)
		}
		defer store.Close()
		owner := common.HexToAddress("0xabcdef000000000000000000000000000000abcd")
		campaign := domain.Campaign{ID: "campaign4152", Name: "updated", TokenID: "token4152", Scope: domain.CampaignScopePublic, Enabled: true}
		_, err = store.UpdateOwnerCampaignWithAuditCASKey(context.Background(), owner, campaign, "owner", os.Getenv("SCAVIUM_4152_VERSION"), "request4152")
		if err != nil {
			t.Fatal(err)
		}
		return
	}
	path := filepath.Join(t.TempDir(), "campaign.db")
	store, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	ctx := context.Background()
	owner := common.HexToAddress("0xabcdef000000000000000000000000000000abcd")
	now := formatTime(time.Now().UTC())
	_, err = store.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES (?,?,?,'erc20','0x0000000000000000000000000000000000000001',18,'1','0',1,?,'wallet_registration','',?,?)`, "token4152", "TOK", "Token", owner.Hex(), now, now)
	if err != nil {
		t.Fatal(err)
	}
	campaign := domain.Campaign{ID: "campaign4152", Name: "original", TokenID: "token4152", Scope: domain.CampaignScopePublic, Enabled: true}
	created, err := store.CreateOwnerCampaignWithAudit(ctx, owner, campaign, "owner")
	if err != nil {
		t.Fatal(err)
	}
	expected := formatTime(created.UpdatedAt)
	run := func() error {
		cmd := exec.Command(os.Args[0], "-test.run=^TestOwnerCampaign4152RequestKeyAcrossProcesses$", "-test.count=1")
		cmd.Env = append(os.Environ(), "SCAVIUM_4152_CHILD=1", "SCAVIUM_4152_DB="+path, "SCAVIUM_4152_VERSION="+expected)
		out, err := cmd.CombinedOutput()
		if err != nil {
			return errors.New(err.Error() + ": " + strings.TrimSpace(string(out)))
		}
		return nil
	}
	// Replay after process exit: persisted result must survive process boundary.
	if err := run(); err != nil {
		t.Fatalf("first process: %v", err)
	}
	if err := run(); err != nil {
		t.Fatalf("replay process: %v", err)
	}
	var audits, ledger int
	if err := store.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='campaign_update' AND target='campaign4152'`).Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if err := store.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM owner_campaign_request_results WHERE request_key='request4152'`).Scan(&ledger); err != nil {
		t.Fatal(err)
	}
	if audits != 1 || ledger != 1 {
		t.Fatalf("audits=%d ledger=%d", audits, ledger)
	}
	// Independent processes simultaneously replay the already committed request.
	var wg sync.WaitGroup
	errs := make([]error, 3)
	for i := range errs {
		wg.Add(1)
		go func(i int) { defer wg.Done(); errs[i] = run() }(i)
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Fatalf("parallel replay %d: %v", i, err)
		}
	}
}
