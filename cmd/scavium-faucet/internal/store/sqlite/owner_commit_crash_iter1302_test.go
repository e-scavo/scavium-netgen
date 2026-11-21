package sqlite

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// The child exits without running defers at either side of a SQLite COMMIT.
// The parent verifies that the campaign and its audit record cannot diverge.
func TestOwner1302CommitExitChild(t *testing.T) {
	mode := os.Getenv("SCAVIUM_OWNER1302_MODE")
	if mode == "" {
		return
	}
	s, err := Open(os.Getenv("SCAVIUM_OWNER1302_DB"))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	now := formatTime(time.Now().UTC())
	_, err = tx.ExecContext(ctx, `UPDATE campaigns SET name='after1302' WHERE id='campaign1302'`)
	if err != nil {
		t.Fatal(err)
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO admin_audit_logs (action,actor,target,detail,created_at) VALUES ('campaign_update','actor1302','campaign1302','commit_boundary',?)`, now)
	if err != nil {
		t.Fatal(err)
	}
	if mode == "after" || mode == "kill_after" {
		if err := tx.Commit(); err != nil {
			t.Fatal(err)
		}
		fmt.Println("OWNER1302_COMMITTED")
	} else if mode == "before" || mode == "kill_before" {
		fmt.Println("OWNER1302_UNCOMMITTED")
	} else {
		t.Fatal("unknown mode")
	}
	_ = os.Stdout.Sync()
	if strings.HasPrefix(mode, "kill_") {
		for {
			time.Sleep(time.Hour)
		}
	}
	os.Exit(0)
}

func TestOwner1302ProcessExitBeforeCommitRollsBackCampaignAndAudit(t *testing.T) {
	checkOwnerCommit1302(t, "before")
}
func TestOwner1303ProcessExitAfterCommitPersistsCampaignAndAudit(t *testing.T) {
	checkOwnerCommit1302(t, "after")
}
func TestOwner1304SIGKILLBeforeCommitRollsBackCampaignAndAudit(t *testing.T) {
	checkOwnerCommit1302(t, "kill_before")
}
func TestOwner1305SIGKILLAfterCommitPersistsCampaignAndAudit(t *testing.T) {
	checkOwnerCommit1302(t, "kill_after")
}
func checkOwnerCommit1302(t *testing.T, mode string) {
	s := openTempStore(t)
	ctx := context.Background()
	owner := common.HexToAddress("0x0000000000000000000000000000000000001302")
	now := formatTime(time.Now().UTC())
	_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES ('token1302','T','Token','erc20','0x0000000000000000000000000000000000000001',18,'1','0',1,?,'wallet_registration','',?,?)`, owner.Hex(), now, now)
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.CreateOwnerCampaignWithAudit(ctx, owner, domain.Campaign{ID: "campaign1302", Name: "before1302", TokenID: "token1302", Scope: domain.CampaignScopePublic, Enabled: true}, "actor1302")
	if err != nil {
		t.Fatal(err)
	}
	var path string
	if err := s.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestOwner1302CommitExitChild$", "-test.v")
	cmd.Env = append(os.Environ(), "SCAVIUM_OWNER1302_MODE="+mode, "SCAVIUM_OWNER1302_DB="+path)
	var output []byte
	if strings.HasPrefix(mode, "kill_") {
		// A pipe can deadlock on SIGKILL when descendants inherit its writer.
		// Use a file and wait for the durable child checkpoint before killing.
		out, e := os.CreateTemp(t.TempDir(), "child-checkpoint-*")
		if e != nil {
			t.Fatal(e)
		}
		defer out.Close()
		cmd.Stdout, cmd.Stderr = out, out
		if e = cmd.Start(); e != nil {
			t.Fatal(e)
		}
		marker := "OWNER1302_UNCOMMITTED"
		if mode == "kill_after" {
			marker = "OWNER1302_COMMITTED"
		}
		deadline := time.Now().Add(20 * time.Second)
		found := false
		for time.Now().Before(deadline) {
			output, _ = os.ReadFile(out.Name())
			if strings.Contains(string(output), marker) {
				found = true
				break
			}
			time.Sleep(20 * time.Millisecond)
		}
		if !found {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
			t.Fatalf("child did not reach %s: %s", marker, output)
		}
		if e := cmd.Process.Signal(syscall.SIGKILL); e != nil {
			t.Fatal(e)
		}
		_ = cmd.Wait()
		output, _ = os.ReadFile(out.Name())
	} else {
		var e error
		output, e = cmd.CombinedOutput()
		if e != nil {
			t.Fatalf("child %s: %v %s", mode, e, output)
		}
	}
	marker := "OWNER1302_UNCOMMITTED"
	if mode == "after" || mode == "kill_after" {
		marker = "OWNER1302_COMMITTED"
	}
	if !strings.Contains(string(output), marker) {
		t.Fatalf("missing checkpoint: %s", output)
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	var name string
	if err := reopened.db.QueryRowContext(ctx, `SELECT name FROM campaigns WHERE id='campaign1302'`).Scan(&name); err != nil {
		t.Fatal(err)
	}
	var audits int
	if err := reopened.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target='campaign1302' AND detail='commit_boundary'`).Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if (mode == "before" || mode == "kill_before") && (name != "before1302" || audits != 0) {
		t.Fatalf("uncommitted change leaked: name=%q audits=%d", name, audits)
	}
	if (mode == "after" || mode == "kill_after") && (name != "after1302" || audits != 1) {
		t.Fatalf("committed pair diverged: name=%q audits=%d", name, audits)
	}
}
