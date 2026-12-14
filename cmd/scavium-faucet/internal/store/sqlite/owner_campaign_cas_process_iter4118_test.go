package sqlite

import (
	"context"
	"errors"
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

// Iter4118: two OS processes race with the same version but different values.
func TestOwnerCampaign4118CASProcessHelper(t *testing.T) {
	if os.Getenv("SCAVIUM_CAS_HELPER_4118") != "1" {
		return
	}
	path, dir, id, expected := os.Getenv("SCAVIUM_CAS_DB_4118"), os.Getenv("SCAVIUM_CAS_BARRIER_4118"), os.Getenv("SCAVIUM_CAS_ID_4118"), os.Getenv("SCAVIUM_CAS_VERSION_4118")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := os.WriteFile(filepath.Join(dir, id+".ready"), []byte("1"), 0600); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(12 * time.Second)
	for {
		if _, err := os.Stat(filepath.Join(dir, "start")); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("barrier timeout")
		}
		time.Sleep(10 * time.Millisecond)
	}
	owner := common.HexToAddress("0xabcdef000000000000000000000000000000abcd")
	c := domain.Campaign{ID: "campaign4118", Name: "revision-" + id, TokenID: "token4118", Scope: domain.CampaignScopePublic, Enabled: true}
	_, err = s.UpdateOwnerCampaignWithAuditCAS(context.Background(), owner, c, "owner", expected)
	if err == nil {
		fmt.Println("CAS_4118=COMMITTED")
	} else if errors.Is(err, ErrCampaignVersionConflict) {
		fmt.Println("CAS_4118=CONFLICT")
	} else {
		fmt.Printf("CAS_4118=REJECTED %v\n", err)
	}
}

func TestOwnerCampaign4118CASIndependentProcesses(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cas.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	owner := common.HexToAddress("0xabcdef000000000000000000000000000000abcd")
	now := formatTime(time.Now().UTC())
	_, err = s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES (?,?,?,'erc20','0x0000000000000000000000000000000000000001',18,'1','0',1,?,'wallet_registration','',?,?)`, "token4118", "TOK", "Token", owner.Hex(), now, now)
	if err != nil {
		t.Fatal(err)
	}
	c := domain.Campaign{ID: "campaign4118", Name: "original", TokenID: "token4118", Scope: domain.CampaignScopePublic, Enabled: true}
	created, err := s.CreateOwnerCampaignWithAudit(ctx, owner, c, "owner")
	if err != nil {
		t.Fatal(err)
	}
	version := formatTime(created.UpdatedAt)
	type result struct {
		out string
		err error
	}
	ch := make(chan result, 2)
	for _, id := range []string{"first", "second"} {
		cmd := exec.Command(os.Args[0], "-test.run=^TestOwnerCampaign4118CASProcessHelper$", "-test.v")
		cmd.Env = append(os.Environ(), "SCAVIUM_CAS_HELPER_4118=1", "SCAVIUM_CAS_DB_4118="+path, "SCAVIUM_CAS_BARRIER_4118="+dir, "SCAVIUM_CAS_ID_4118="+id, "SCAVIUM_CAS_VERSION_4118="+version)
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
	if err := os.WriteFile(filepath.Join(dir, "start"), []byte("go"), 0600); err != nil {
		t.Fatal(err)
	}
	wins := 0
	for i := 0; i < 2; i++ {
		r := <-ch
		if r.err != nil {
			t.Fatalf("child error %v: %s", r.err, r.out)
		}
		if strings.Contains(r.out, "CAS_4118=COMMITTED") {
			wins++
		}
	}
	if wins != 1 {
		t.Fatalf("committed processes=%d want 1", wins)
	}
	persisted, err := s.GetCampaign(ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if persisted.Name != "revision-first" && persisted.Name != "revision-second" {
		t.Fatalf("unexpected campaign name %q", persisted.Name)
	}
	var audits int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target=? AND action='campaign_update'`, c.ID).Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if audits != 1 {
		t.Fatalf("update audits=%d want 1", audits)
	}
}
