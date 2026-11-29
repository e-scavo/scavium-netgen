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

// Competing actors must not claim the same update idempotency receipt.
func isCampaign4414Busy(err error) bool {
	s := strings.ToLower(err.Error())
	return strings.Contains(s, "busy") || strings.Contains(s, "locked")
}

func TestCampaign4414UpdateFirstWriteActorConflictAcrossProcesses(t *testing.T) {
	const key = "update-key-4414"
	if os.Getenv("SCAVIUM_4414_CHILD") == "1" {
		ready := os.Getenv("SCAVIUM_4414_READY")
		if err := os.WriteFile(ready, []byte("ready"), 0600); err != nil {
			t.Fatal(err)
		}
		gate := os.Getenv("SCAVIUM_4414_GATE")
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
		s, err := Open(os.Getenv("SCAVIUM_4414_DB"))
		if err != nil {
			t.Fatal(err)
		}
		defer s.Close()
		c, err := s.GetCampaign(context.Background(), "campaign-4414")
		if err != nil {
			t.Fatal(err)
		}
		c.Name = "Updated"
		_, err = s.UpdateCampaignKey4402(context.Background(), c, os.Getenv("SCAVIUM_4414_ACTOR"), key)
		// SQLite may reject one concurrent transaction before the receipt is visible.
		if err != nil && !errors.Is(err, ErrCampaignMutationKeyConflict4399) && !isCampaign4414Busy(err) {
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
	if _, err := s.CreateCampaign(context.Background(), domain.Campaign{ID: "campaign-4414", Name: "Original", Scope: domain.CampaignScopePublic, Enabled: true, CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatal(err)
	}
	actors := []string{"alice", "bob"}
	gate := filepath.Join(dir, "go")
	var wg sync.WaitGroup
	errs := make([]error, len(actors))
	for i, actor := range actors {
		i, actor := i, actor
		wg.Add(1)
		go func() {
			defer wg.Done()
			cmd := exec.Command(os.Args[0], "-test.run=^TestCampaign4414UpdateFirstWriteActorConflictAcrossProcesses$", "-test.count=1")
			cmd.Env = append(os.Environ(), "SCAVIUM_4414_CHILD=1", "SCAVIUM_4414_DB="+db, "SCAVIUM_4414_GATE="+gate, "SCAVIUM_4414_ACTOR="+actor, "SCAVIUM_4414_READY="+filepath.Join(dir, actor))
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
	if err := s.db.QueryRow("SELECT actor FROM admin_campaign_mutation_results WHERE operation='update' AND request_key=?", key).Scan(&owner); err != nil {
		t.Fatal(err)
	}
	if owner != "alice" && owner != "bob" {
		t.Fatalf("invalid owner %q", owner)
	}
	c, err := s.GetCampaign(context.Background(), "campaign-4414")
	if err != nil {
		t.Fatal(err)
	}
	if c.Name != "Updated" {
		t.Fatalf("lost update: %q", c.Name)
	}
	if _, err := s.UpdateCampaignKey4402(context.Background(), c, owner, key); err != nil {
		t.Fatalf("winner replay: %v", err)
	}
	other := "alice"
	if owner == "alice" {
		other = "bob"
	}
	if _, err := s.UpdateCampaignKey4402(context.Background(), c, other, key); !errors.Is(err, ErrCampaignMutationKeyConflict4399) {
		t.Fatalf("loser replay: %v", err)
	}
	var receipts, audits int
	if err := s.db.QueryRow("SELECT COUNT(*) FROM admin_campaign_mutation_results WHERE operation='update' AND request_key=?", key).Scan(&receipts); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRow("SELECT COUNT(*) FROM admin_audit_logs WHERE action='campaign_update' AND target='campaign-4414'").Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if receipts != 1 || audits != 1 {
		t.Fatalf("receipts=%d audits=%d", receipts, audits)
	}
}
