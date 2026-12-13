package sqlite

import (
	"context"
	"errors"
	"fmt"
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

// TestAuthority4346 validates the campaign receipt against independent OS processes.
func TestAuthority4346CampaignAcrossProcesses(t *testing.T) {
	const key = "campaign-multiprocess-4346"
	if os.Getenv("SCAVIUM_4346_CHILD") == "1" {
		s, err := Open(os.Getenv("SCAVIUM_4346_DB"))
		if err != nil {
			t.Fatal(err)
		}
		defer s.Close()
		rpc := activationRPC{owner: common.HexToAddress(os.Getenv("SCAVIUM_4346_OWNER")), chainID: 31337}
		for i := 0; i < 35; i++ {
			err = s.RevalidateAndEnableCampaignKey4330(context.Background(), os.Getenv("SCAVIUM_4346_CAMPAIGN"), os.Getenv("SCAVIUM_4346_ACTOR"), rpc, 31337, 2, common.Hash{}, key)
			if err == nil || (os.Getenv("SCAVIUM_4346_CONFLICT") == "1" && errors.Is(err, ErrVerifiedActivationKeyConflict4330)) {
				return
			}
			low := strings.ToLower(err.Error())
			if !strings.Contains(low, "locked") && !strings.Contains(low, "busy") {
				t.Fatal(err)
			}
			time.Sleep(time.Duration(i+1) * 20 * time.Millisecond)
		}
		t.Fatal("sqlite busy retry exhausted")
	}
	path := filepath.Join(t.TempDir(), "campaign.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	id, _, owner := setupActivationToken(t, s)
	rpc := activationRPC{owner: owner, chainID: 31337}
	if err := s.RevalidateAndEnableToken(context.Background(), id, "operator", rpc, 31337, 2, common.Hash{}); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	c := domain.Campaign{ID: "campaign-4346", Name: "Concurrent activation", TokenID: id, Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now}
	if _, err := s.CreateCampaign(context.Background(), c); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	errs := make([]error, 3)
	for i := range errs {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			cmd := exec.Command(os.Args[0], "-test.run=^TestAuthority4346CampaignAcrossProcesses$", "-test.count=1")
			cmd.Env = append(os.Environ(), "SCAVIUM_4346_CHILD=1", "SCAVIUM_4346_DB="+path, "SCAVIUM_4346_CAMPAIGN="+c.ID, "SCAVIUM_4346_OWNER="+owner.Hex(), "SCAVIUM_4346_ACTOR=operator")
			out, e := cmd.CombinedOutput()
			if e != nil {
				errs[i] = fmt.Errorf("child %d: %w: %s", i, e, out)
			}
		}(i)
	}
	wg.Wait()
	for _, e := range errs {
		if e != nil {
			t.Fatal(e)
		}
	}
	for _, q := range []string{`SELECT COUNT(*) FROM admin_verified_activation_results WHERE kind='campaign' AND request_key='campaign-multiprocess-4346'`, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='campaign_enable_authority_revalidated' AND target='campaign-4346'`} {
		var n int
		err := s.db.QueryRowContext(context.Background(), q).Scan(&n)
		if err != nil || n != 1 {
			t.Fatalf("%s: %d %v", q, n, err)
		}
	}
}

// TestAuthority4347 verifies cross-process conflicting actor cannot claim the receipt.
func TestAuthority4347CampaignActorConflictAcrossProcesses(t *testing.T) {
	path := filepath.Join(t.TempDir(), "campaign-conflict.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	id, _, owner := setupActivationToken(t, s)
	rpc := activationRPC{owner: owner, chainID: 31337}
	ctx := context.Background()
	if err := s.RevalidateAndEnableToken(ctx, id, "operator", rpc, 31337, 2, common.Hash{}); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	c := domain.Campaign{ID: "campaign-4347", Name: "Conflict activation", TokenID: id, Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now}
	if _, err := s.CreateCampaign(ctx, c); err != nil {
		t.Fatal(err)
	}
	if err := s.RevalidateAndEnableCampaignKey4330(ctx, c.ID, "operator", rpc, 31337, 2, common.Hash{}, "campaign-multiprocess-4346"); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestAuthority4346CampaignAcrossProcesses$", "-test.count=1")
	cmd.Env = append(os.Environ(), "SCAVIUM_4346_CHILD=1", "SCAVIUM_4346_CONFLICT=1", "SCAVIUM_4346_DB="+path, "SCAVIUM_4346_CAMPAIGN="+c.ID, "SCAVIUM_4346_OWNER="+owner.Hex(), "SCAVIUM_4346_ACTOR=intruder")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("cross-process conflict: %v: %s", err, out)
	}
	var n int
	for _, q := range []string{`SELECT COUNT(*) FROM admin_verified_activation_results WHERE kind='campaign' AND request_key='campaign-multiprocess-4346' AND actor='operator'`, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='campaign_enable_authority_revalidated' AND target='campaign-4347'`} {
		if err := s.db.QueryRowContext(ctx, q).Scan(&n); err != nil || n != 1 {
			t.Fatalf("%s: %d %v", q, n, err)
		}
	}
}
