package sqlite

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// The child holds an uncommitted revocation while its parent kills the process.
func TestRevocation4713UncommittedChild(t *testing.T) {
	if os.Getenv("SCAVIUM_REVOCATION_4713_CHILD") != "1" {
		return
	}
	s, err := Open(os.Getenv("SCAVIUM_REVOCATION_4713_DB"))
	if err != nil {
		t.Fatal(err)
	}
	tx, err := s.db.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = tx.Exec(`UPDATE faucet_tokens SET enabled=0 WHERE id='race4713'`); err != nil {
		t.Fatal(err)
	}
	if _, err = tx.Exec(`UPDATE campaigns SET enabled=0 WHERE id='camp4713'`); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(os.Getenv("SCAVIUM_REVOCATION_4713_READY"), []byte("ready"), 0600); err != nil {
		t.Fatal(err)
	}
	// The parent must kill us before we commit or roll back.
	select {}
}

func TestRevocation4713KillDuringTransaction(t *testing.T) {
	if os.Getenv("SCAVIUM_REVOCATION_4713_CHILD") == "1" {
		return
	}
	for i := 0; i < 3; i++ {
		s := openTempStore(t)
		var seq int
		var name, path string
		if err := s.db.QueryRow(`PRAGMA database_list`).Scan(&seq, &name, &path); err != nil {
			t.Fatal(err)
		}
		now := formatTime(time.Now().UTC())
		if _, err := s.db.Exec(`INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,source,metadata,owner_address,created_at,updated_at) VALUES ('race4713','R','Race','native','',18,'1','1',1,'','','',?,?)`, now, now); err != nil {
			t.Fatal(err)
		}
		if _, err := s.db.Exec(`INSERT INTO campaigns (id,name,token_id,scope,enabled,created_at,updated_at) VALUES ('camp4713','Race campaign','race4713','public',1,?,?)`, now, now); err != nil {
			t.Fatal(err)
		}
		ready := filepath.Join(t.TempDir(), "ready")
		cmd := exec.Command(os.Args[0], "-test.run=^TestRevocation4713UncommittedChild$")
		cmd.Env = append(os.Environ(), "SCAVIUM_REVOCATION_4713_CHILD=1", "SCAVIUM_REVOCATION_4713_DB="+path, "SCAVIUM_REVOCATION_4713_READY="+ready)
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		deadline := time.Now().Add(8 * time.Second)
		for {
			if _, err := os.Stat(ready); err == nil {
				break
			}
			if time.Now().After(deadline) {
				cmd.Process.Kill()
				cmd.Wait()
				t.Fatal("child did not acquire transaction")
			}
			time.Sleep(10 * time.Millisecond)
		}
		if err := cmd.Process.Signal(syscall.SIGKILL); err != nil {
			t.Fatal(err)
		}
		if err := cmd.Wait(); err == nil || !strings.Contains(err.Error(), "signal: killed") {
			t.Fatalf("unexpected child exit: %v", err)
		}
		reopened, err := Open(path)
		if err != nil {
			t.Fatal(err)
		}
		var token, campaign int
		if err := reopened.db.QueryRow(`SELECT enabled FROM faucet_tokens WHERE id='race4713'`).Scan(&token); err != nil {
			t.Fatal(err)
		}
		if err := reopened.db.QueryRow(`SELECT enabled FROM campaigns WHERE id='camp4713'`).Scan(&campaign); err != nil {
			t.Fatal(err)
		}
		if token != 1 || campaign != 1 {
			t.Fatalf("uncommitted revocation survived SIGKILL: token=%d campaign=%d", token, campaign)
		}
		if err := reopened.SetCampaignEnabled(context.Background(), "camp4713", false); err != nil {
			t.Fatal(err)
		}
		if err := reopened.SetFaucetTokenEnabled(context.Background(), "race4713", false); err != nil {
			t.Fatal(err)
		}
		reopened.Close()
		s.Close()
	}
}
