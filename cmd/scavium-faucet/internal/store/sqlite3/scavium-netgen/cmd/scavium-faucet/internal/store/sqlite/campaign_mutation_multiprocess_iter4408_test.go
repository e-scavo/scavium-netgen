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

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Each child has its own Go runtime and SQLite connection.
func TestCampaign4408MutationReceiptsAcrossProcesses(t *testing.T) {
	if os.Getenv("SCAVIUM_4408_CHILD") == "1" {
		s, err := Open(os.Getenv("SCAVIUM_4408_DB"))
		if err != nil {
			t.Fatal(err)
		}
		defer s.Close()
		ctx := context.Background()
		switch os.Getenv("SCAVIUM_4408_OP") {
		case "update":
			c, err := s.GetCampaign(ctx, "campaign-4408")
			if err != nil {
				t.Fatal(err)
			}
			c.Name = "Updated"
			if _, err = s.UpdateCampaignKey4402(ctx, c, "operator", "key-update-4408"); err != nil {
				t.Fatal(err)
			}
		case "disable":
			if err := s.DisableCampaignKey4399(ctx, "campaign-4408", "operator", "key-disable-4408"); err != nil {
				t.Fatal(err)
			}
		case "stale-update":
			c, err := s.GetCampaign(ctx, "campaign-4408")
			if err != nil {
				t.Fatal(err)
			}
			c.Name = "Updated"
			c.Enabled = true
			if _, err = s.UpdateCampaignKey4402(ctx, c, "operator", "key-update-4408"); err == nil {
				t.Fatal("stale update receipt unexpectedly replayed")
			}
		case "conflict-disable":
			if err := s.DisableCampaignKey4399(ctx, "campaign-4408", "another-operator", "key-disable-4408"); !errors.Is(err, ErrCampaignMutationKeyConflict4399) {
				t.Fatalf("disable conflict: %v", err)
			}
		case "conflict-update":
			c, err := s.GetCampaign(ctx, "campaign-4408")
			if err != nil {
				t.Fatal(err)
			}
			c.Name = "Updated"
			c.Enabled = true
			if _, err = s.UpdateCampaignKey4402(ctx, c, "another-operator", "key-update-4408"); !errors.Is(err, ErrCampaignMutationKeyConflict4399) {
				t.Fatalf("update conflict: %v", err)
			}
		default:
			t.Fatal("invalid child operation")
		}
		return
	}
	path := filepath.Join(t.TempDir(), "multiprocess.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	if _, err := s.CreateCampaign(ctx, domain.Campaign{ID: "campaign-4408", Name: "Original", Scope: domain.CampaignScopePublic, Enabled: true, CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatal(err)
	}
	run := func(op string) error {
		cmd := exec.Command(os.Args[0], "-test.run=^TestCampaign4408MutationReceiptsAcrossProcesses$", "-test.count=1")
		cmd.Env = append(os.Environ(), "SCAVIUM_4408_CHILD=1", "SCAVIUM_4408_DB="+path, "SCAVIUM_4408_OP="+op)
		out, err := cmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("%s: %w: %s", op, err, strings.TrimSpace(string(out)))
		}
		return nil
	}
	// A committed response can be lost; a different process must replay it.
	for _, op := range []string{"update", "update", "disable", "disable"} {
		if err := run(op); err != nil {
			t.Fatal(err)
		}
	}
	// A committed disable cannot be undone by replaying the old update receipt.
	// Keys owned by another actor must not be accepted by a new process.
	for _, op := range []string{"stale-update", "conflict-update", "conflict-disable"} {
		if err := run(op); err != nil {
			t.Fatal(err)
		}
	}
	// Independent processes simultaneously replay committed disable receipts.
	var wg sync.WaitGroup
	errs := make([]error, 8)
	for i := range errs {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			op := "disable"
			errs[i] = run(op)
		}(i)
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Fatalf("replay %d: %v", i, err)
		}
	}
	for _, item := range []struct{ op, action string }{{"update", "campaign_update"}, {"disable", "campaign_disable"}} {
		var receipts, audits int
		if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_campaign_mutation_results WHERE operation=? AND campaign_id='campaign-4408'", item.op).Scan(&receipts); err != nil {
			t.Fatal(err)
		}
		if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_audit_logs WHERE action=? AND target='campaign-4408'", item.action).Scan(&audits); err != nil {
			t.Fatal(err)
		}
		if receipts != 1 || audits != 1 {
			t.Fatalf("%s receipts=%d audits=%d", item.op, receipts, audits)
		}
	}
	c, err := s.GetCampaign(ctx, "campaign-4408")
	if err != nil {
		t.Fatal(err)
	}
	if c.Enabled || c.Name != "Updated" {
		t.Fatalf("unexpected persisted campaign: %+v", c)
	}
}
