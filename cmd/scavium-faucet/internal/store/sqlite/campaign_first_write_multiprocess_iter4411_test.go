package sqlite

import (
	"context"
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

// Tests first writes, not just replays, from independent SQLite processes.
func TestCampaign4411ConcurrentFirstWritesAcrossProcesses(t *testing.T) {
	if os.Getenv("SCAVIUM_4411_CHILD") == "1" {
		gate := os.Getenv("SCAVIUM_4411_GATE")
		if err := os.WriteFile(os.Getenv("SCAVIUM_4411_READY"), []byte("ready"), 0600); err != nil {
			t.Fatal(err)
		}
		deadline := time.Now().Add(15 * time.Second)
		for {
			if _, err := os.Stat(gate); err == nil {
				break
			}
			if time.Now().After(deadline) {
				t.Fatal("gate timeout")
			}
			time.Sleep(10 * time.Millisecond)
		}
		s, err := Open(os.Getenv("SCAVIUM_4411_DB"))
		if err != nil {
			t.Fatal(err)
		}
		defer s.Close()
		ctx := context.Background()
		switch os.Getenv("SCAVIUM_4411_OP") {
		case "disable":
			err = s.DisableCampaignKey4399(ctx, "campaign-4411", "operator", "disable-4411")
		case "update":
			var c domain.Campaign
			c, err = s.GetCampaign(ctx, "campaign-4411")
			if err == nil {
				c.Name = "Updated"
				_, err = s.UpdateCampaignKey4402(ctx, c, "operator", "update-4411")
			}
		default:
			t.Fatal("unknown operation")
		}
		// SQLITE_BUSY is a legitimate result for a competing first transaction;
		// its caller must retry the same key. All other errors fail the test.
		if err != nil && !strings.Contains(strings.ToLower(err.Error()), "busy") && !strings.Contains(strings.ToLower(err.Error()), "locked") {
			t.Fatal(err)
		}
		return
	}
	for _, op := range []string{"disable", "update"} {
		t.Run(op, func(t *testing.T) {
			dir := t.TempDir()
			db := filepath.Join(dir, "shared.db")
			s, err := Open(db)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			now := time.Now().UTC()
			if _, err = s.CreateCampaign(context.Background(), domain.Campaign{ID: "campaign-4411", Name: "Original", Scope: domain.CampaignScopePublic, Enabled: true, CreatedAt: now, UpdatedAt: now}); err != nil {
				t.Fatal(err)
			}
			gate := filepath.Join(dir, "go")
			const n = 4
			var wg sync.WaitGroup
			errs := make([]error, n)
			for i := 0; i < n; i++ {
				i := i
				wg.Add(1)
				go func() {
					defer wg.Done()
					ready := filepath.Join(dir, fmt.Sprintf("ready-%d", i))
					cmd := exec.Command(os.Args[0], "-test.run=^TestCampaign4411ConcurrentFirstWritesAcrossProcesses$", "-test.count=1")
					cmd.Env = append(os.Environ(), "SCAVIUM_4411_CHILD=1", "SCAVIUM_4411_OP="+op, "SCAVIUM_4411_DB="+db, "SCAVIUM_4411_GATE="+gate, "SCAVIUM_4411_READY="+ready)
					out, e := cmd.CombinedOutput()
					if e != nil {
						errs[i] = fmt.Errorf("child %d: %w: %s", i, e, out)
					}
				}()
			}
			deadline := time.Now().Add(15 * time.Second)
			for {
				all := true
				for i := 0; i < n; i++ {
					if _, err := os.Stat(filepath.Join(dir, fmt.Sprintf("ready-%d", i))); err != nil {
						all = false
						break
					}
				}
				if all {
					break
				}
				if time.Now().After(deadline) {
					t.Fatal("children not ready")
				}
				time.Sleep(10 * time.Millisecond)
			}
			if err := os.WriteFile(gate, []byte("go"), 0600); err != nil {
				t.Fatal(err)
			}
			wg.Wait()
			for _, err := range errs {
				if err != nil {
					t.Fatal(err)
				}
			}
			// After racing, a retry of the original request key must converge.
			ctx := context.Background()
			if op == "disable" {
				if err := s.DisableCampaignKey4399(ctx, "campaign-4411", "operator", "disable-4411"); err != nil {
					t.Fatal(err)
				}
			} else {
				c, err := s.GetCampaign(ctx, "campaign-4411")
				if err != nil {
					t.Fatal(err)
				}
				c.Name = "Updated"
				if _, err = s.UpdateCampaignKey4402(ctx, c, "operator", "update-4411"); err != nil {
					t.Fatal(err)
				}
			}
			var receipts, audits int
			if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_campaign_mutation_results WHERE operation=? AND campaign_id='campaign-4411'", op).Scan(&receipts); err != nil {
				t.Fatal(err)
			}
			action := "campaign_" + op
			if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_audit_logs WHERE action=? AND target='campaign-4411'", action).Scan(&audits); err != nil {
				t.Fatal(err)
			}
			if receipts != 1 || audits != 1 {
				t.Fatalf("%s receipts=%d audits=%d", op, receipts, audits)
			}
		})
	}
}

// A second operator cannot claim a receipt created by the winner of the race.
func TestCampaign4412ConcurrentFirstWriteActorConflict(t *testing.T) {
	if os.Getenv("SCAVIUM_4412_CHILD") == "1" {
		gate := os.Getenv("SCAVIUM_4412_GATE")
		if err := os.WriteFile(os.Getenv("SCAVIUM_4412_READY"), []byte("ready"), 0600); err != nil {
			t.Fatal(err)
		}
		deadline := time.Now().Add(15 * time.Second)
		for {
			if _, err := os.Stat(gate); err == nil {
				break
			}
			if time.Now().After(deadline) {
				t.Fatal("gate timeout")
			}
			time.Sleep(10 * time.Millisecond)
		}
		s, err := Open(os.Getenv("SCAVIUM_4412_DB"))
		if err != nil {
			t.Fatal(err)
		}
		defer s.Close()
		err = s.DisableCampaignKey4399(context.Background(), "campaign-4412", os.Getenv("SCAVIUM_4412_ACTOR"), "shared-key-4412")
		if err != nil && !strings.Contains(strings.ToLower(err.Error()), "busy") && !strings.Contains(strings.ToLower(err.Error()), "locked") && err != ErrCampaignMutationKeyConflict4399 && err != ErrNotFound {
			t.Fatal(err)
		}
		return
	}
	dir := t.TempDir()
	db := filepath.Join(dir, "shared.db")
	s, err := Open(db)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	if _, err = s.CreateCampaign(context.Background(), domain.Campaign{ID: "campaign-4412", Name: "Original", Scope: domain.CampaignScopePublic, Enabled: true, CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatal(err)
	}
	gate := filepath.Join(dir, "go")
	actors := []string{"alice", "bob"}
	errs := make([]error, len(actors))
	var wg sync.WaitGroup
	for i, actor := range actors {
		i, actor := i, actor
		wg.Add(1)
		go func() {
			defer wg.Done()
			cmd := exec.Command(os.Args[0], "-test.run=^TestCampaign4412ConcurrentFirstWriteActorConflict$", "-test.count=1")
			cmd.Env = append(os.Environ(), "SCAVIUM_4412_CHILD=1", "SCAVIUM_4412_DB="+db, "SCAVIUM_4412_GATE="+gate, "SCAVIUM_4412_ACTOR="+actor, "SCAVIUM_4412_READY="+filepath.Join(dir, actor))
			out, e := cmd.CombinedOutput()
			if e != nil {
				errs[i] = fmt.Errorf("%s: %w: %s", actor, e, out)
			}
		}()
	}
	deadline := time.Now().Add(15 * time.Second)
	for {
		all := true
		for _, actor := range actors {
			if _, err := os.Stat(filepath.Join(dir, actor)); err != nil {
				all = false
			}
		}
		if all {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("children not ready")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err := os.WriteFile(gate, []byte("go"), 0600); err != nil {
		t.Fatal(err)
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	var owner string
	if err := s.db.QueryRow("SELECT actor FROM admin_campaign_mutation_results WHERE operation='disable' AND request_key='shared-key-4412'").Scan(&owner); err != nil {
		t.Fatal(err)
	}
	if owner != "alice" && owner != "bob" {
		t.Fatalf("unexpected receipt actor %q", owner)
	}
	other := "alice"
	if owner == "alice" {
		other = "bob"
	}
	if err := s.DisableCampaignKey4399(context.Background(), "campaign-4412", owner, "shared-key-4412"); err != nil {
		t.Fatal(err)
	}
	if err := s.DisableCampaignKey4399(context.Background(), "campaign-4412", other, "shared-key-4412"); err != ErrCampaignMutationKeyConflict4399 {
		t.Fatalf("loser should conflict, got %v", err)
	}
	var receipts, audits int
	if err := s.db.QueryRow("SELECT COUNT(*) FROM admin_campaign_mutation_results WHERE operation='disable' AND request_key='shared-key-4412'").Scan(&receipts); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRow("SELECT COUNT(*) FROM admin_audit_logs WHERE action='campaign_disable' AND target='campaign-4412'").Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if receipts != 1 || audits != 1 {
		t.Fatalf("receipts=%d audits=%d", receipts, audits)
	}
}
