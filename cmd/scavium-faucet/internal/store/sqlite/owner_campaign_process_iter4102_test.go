package sqlite

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter4102: separate operating-system processes, not merely independent handles.
func TestOwnerCampaign4102ProcessHelper(t *testing.T) {
	if os.Getenv("SCAVIUM_OWNER_HELPER_4102") != "1" {
		return
	}
	path, dir, id := os.Getenv("SCAVIUM_OWNER_DB_4102"), os.Getenv("SCAVIUM_OWNER_BARRIER_4102"), os.Getenv("SCAVIUM_OWNER_ID_4102")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err = os.WriteFile(filepath.Join(dir, id+".ready"), []byte("1"), 0600); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(12 * time.Second)
	for {
		if _, err = os.Stat(filepath.Join(dir, "start")); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("barrier timeout")
		}
		time.Sleep(10 * time.Millisecond)
	}
	owner := common.HexToAddress("0xabcdef000000000000000000000000000000abcd")
	c := domain.Campaign{ID: "campaign4102", Name: "process-" + id, TokenID: "token4102", Scope: domain.CampaignScopePublic, Enabled: true}
	_, err = s.CreateOwnerCampaignWithAudit(context.Background(), owner, c, "owner")
	if err == nil {
		fmt.Println("OWNER_4102=COMMITTED")
	} else {
		fmt.Printf("OWNER_4102=REJECTED %v\n", err)
	}
}

func TestOwnerCampaign4102IndependentProcessesNoDuplicate(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "owner.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	owner := common.HexToAddress("0xabcdef000000000000000000000000000000abcd")
	now := formatTime(time.Now().UTC())
	_, err = s.db.ExecContext(context.Background(), `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES (?,?,?,'erc20','0x0000000000000000000000000000000000000001',18,'1','0',1,?,'wallet_registration','',?,?)`, "token4102", "TOK", "Token", owner.Hex(), now, now)
	if err != nil {
		t.Fatal(err)
	}
	type result struct {
		out string
		err error
	}
	ch := make(chan result, 2)
	for _, id := range []string{"first", "second"} {
		cmd := exec.Command(os.Args[0], "-test.run=^TestOwnerCampaign4102ProcessHelper$", "-test.v")
		cmd.Env = append(os.Environ(), "SCAVIUM_OWNER_HELPER_4102=1", "SCAVIUM_OWNER_DB_4102="+path, "SCAVIUM_OWNER_BARRIER_4102="+dir, "SCAVIUM_OWNER_ID_4102="+id)
		go func() { b, e := cmd.CombinedOutput(); ch <- result{string(b), e} }()
	}
	deadline := time.Now().Add(12 * time.Second)
	for {
		_, a := os.Stat(filepath.Join(dir, "first.ready"))
		_, b := os.Stat(filepath.Join(dir, "second.ready"))
		if a == nil && b == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("children not ready")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err = os.WriteFile(filepath.Join(dir, "start"), []byte("go"), 0600); err != nil {
		t.Fatal(err)
	}
	wins := 0
	for i := 0; i < 2; i++ {
		r := <-ch
		if r.err != nil {
			t.Fatalf("child %v: %s", r.err, r.out)
		}
		if strings.Contains(r.out, "OWNER_4102=COMMITTED") {
			wins++
		}
	}
	if wins != 1 {
		t.Fatalf("committed processes=%d want 1", wins)
	}
	var campaigns, audits int
	if err = s.db.QueryRow(`SELECT COUNT(*) FROM campaigns WHERE id='campaign4102'`).Scan(&campaigns); err != nil {
		t.Fatal(err)
	}
	if err = s.db.QueryRow(`SELECT COUNT(*) FROM admin_audit_logs WHERE target='campaign4102' AND action='campaign_create'`).Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if campaigns != 1 || audits != 1 {
		t.Fatalf("campaigns=%d audits=%d", campaigns, audits)
	}
}

// Iter4103: two independent processes must not both disable and audit the same campaign.
func TestOwnerCampaign4103DisableProcessHelper(t *testing.T) {
	if os.Getenv("SCAVIUM_DISABLE_HELPER_4103") != "1" {
		return
	}
	path, dir, id := os.Getenv("SCAVIUM_OWNER_DB_4102"), os.Getenv("SCAVIUM_OWNER_BARRIER_4102"), os.Getenv("SCAVIUM_OWNER_ID_4102")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err = os.WriteFile(filepath.Join(dir, id+".ready"), []byte("1"), 0600); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(12 * time.Second)
	for {
		if _, err = os.Stat(filepath.Join(dir, "start")); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("barrier timeout")
		}
		time.Sleep(10 * time.Millisecond)
	}
	owner := common.HexToAddress("0xabcdef000000000000000000000000000000abcd")
	err = s.DisableOwnerCampaignWithAudit(context.Background(), owner, "campaign4103", "owner")
	if err == nil {
		fmt.Println("DISABLE_4103=COMMITTED")
	} else {
		fmt.Printf("DISABLE_4103=REJECTED %v\n", err)
	}
}

func TestOwnerCampaign4103IndependentProcessesSingleDisable(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "owner.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	owner := common.HexToAddress("0xabcdef000000000000000000000000000000abcd")
	now := formatTime(time.Now().UTC())
	_, err = s.db.ExecContext(context.Background(), `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES (?,?,?,'erc20','0x0000000000000000000000000000000000000001',18,'1','0',1,?,'wallet_registration','',?,?)`, "token4103", "TOK", "Token", owner.Hex(), now, now)
	if err != nil {
		t.Fatal(err)
	}
	c := domain.Campaign{ID: "campaign4103", Name: "before", TokenID: "token4103", Scope: domain.CampaignScopePublic, Enabled: true}
	if _, err = s.CreateOwnerCampaignWithAudit(context.Background(), owner, c, "owner"); err != nil {
		t.Fatal(err)
	}
	type result struct {
		out string
		err error
	}
	ch := make(chan result, 2)
	for _, id := range []string{"first", "second"} {
		cmd := exec.Command(os.Args[0], "-test.run=^TestOwnerCampaign4103DisableProcessHelper$", "-test.v")
		cmd.Env = append(os.Environ(), "SCAVIUM_DISABLE_HELPER_4103=1", "SCAVIUM_OWNER_DB_4102="+path, "SCAVIUM_OWNER_BARRIER_4102="+dir, "SCAVIUM_OWNER_ID_4102="+id)
		go func() { b, e := cmd.CombinedOutput(); ch <- result{string(b), e} }()
	}
	deadline := time.Now().Add(12 * time.Second)
	for {
		_, a := os.Stat(filepath.Join(dir, "first.ready"))
		_, b := os.Stat(filepath.Join(dir, "second.ready"))
		if a == nil && b == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("children not ready")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err = os.WriteFile(filepath.Join(dir, "start"), []byte("go"), 0600); err != nil {
		t.Fatal(err)
	}
	wins := 0
	for i := 0; i < 2; i++ {
		r := <-ch
		if r.err != nil {
			t.Fatalf("child %v: %s", r.err, r.out)
		}
		if strings.Contains(r.out, "DISABLE_4103=COMMITTED") {
			wins++
		}
	}
	if wins != 1 {
		t.Fatalf("committed disables=%d want 1", wins)
	}
	var enabled, audits int
	if err = s.db.QueryRow(`SELECT enabled FROM campaigns WHERE id='campaign4103'`).Scan(&enabled); err != nil {
		t.Fatal(err)
	}
	if err = s.db.QueryRow(`SELECT COUNT(*) FROM admin_audit_logs WHERE target='campaign4103' AND action='campaign_disable'`).Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if enabled != 0 || audits != 1 {
		t.Fatalf("enabled=%d disable audits=%d", enabled, audits)
	}
}
