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

func TestOwnerCampaign4165KeyedCreateFirstWritersProcesses(t *testing.T) {
	const keyEnv = "SCAVIUM_4165_CHILD"
	owner := common.HexToAddress("0xabcdef000000000000000000000000000000abcd")
	campaign := domain.Campaign{ID: "campaign4165", Name: "first", TokenID: "token4165", Scope: domain.CampaignScopePublic, Enabled: true}
	if os.Getenv(keyEnv) == "1" {
		store, err := Open(os.Getenv("SCAVIUM_4165_DB"))
		if err != nil {
			t.Fatal(err)
		}
		defer store.Close()
		for attempt := 0; attempt < 15; attempt++ {
			_, err = store.CreateOwnerCampaignWithAuditKey(context.Background(), owner, campaign, "owner", "request4165")
			if err == nil {
				return
			}
			if !strings.Contains(strings.ToLower(err.Error()), "locked") && !strings.Contains(strings.ToLower(err.Error()), "busy") {
				t.Fatal(err)
			}
			time.Sleep(25 * time.Millisecond)
		}
		t.Fatalf("sqlite remained busy: %v", err)
		return
	}
	path := filepath.Join(t.TempDir(), "multiprocess.db")
	store, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	now := formatTime(time.Now().UTC())
	_, err = store.db.ExecContext(context.Background(), `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES (?,?,?,'erc20','0x0000000000000000000000000000000000000001',18,'1','0',1,?,'wallet_registration','',?,?)`, "token4165", "TOK", "Token", owner.Hex(), now, now)
	if err != nil {
		t.Fatal(err)
	}
	const workers = 3
	errs := make([]error, workers)
	var wg sync.WaitGroup
	for i := range errs {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			cmd := exec.Command(os.Args[0], "-test.run=^TestOwnerCampaign4165KeyedCreateFirstWritersProcesses$", "-test.count=1")
			cmd.Env = append(os.Environ(), keyEnv+"=1", "SCAVIUM_4165_DB="+path)
			out, err := cmd.CombinedOutput()
			if err != nil {
				errs[i] = errors.New(err.Error() + ": " + string(out))
			}
		}(i)
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Fatalf("worker %d: %v", i, err)
		}
	}
	var campaigns, audits, ledger int
	if err := store.db.QueryRow(`SELECT COUNT(*) FROM campaigns WHERE id='campaign4165'`).Scan(&campaigns); err != nil {
		t.Fatal(err)
	}
	if err := store.db.QueryRow(`SELECT COUNT(*) FROM admin_audit_logs WHERE action='campaign_create' AND target='campaign4165'`).Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if err := store.db.QueryRow(`SELECT COUNT(*) FROM owner_campaign_request_results WHERE request_key='request4165'`).Scan(&ledger); err != nil {
		t.Fatal(err)
	}
	if campaigns != 1 || audits != 1 || ledger != 1 {
		t.Fatalf("campaigns=%d audits=%d ledger=%d", campaigns, audits, ledger)
	}
}
