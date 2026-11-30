package sqlite

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"
)

// TestRevocation4710Child is run only in a separate OS process, with its own
// SQLite connection and independent transaction/connection pool.
func TestRevocation4710Child(t *testing.T) {
	if os.Getenv("SCAVIUM_REVOCATION_4710_CHILD") != "1" {
		return
	}
	path := os.Getenv("SCAVIUM_REVOCATION_4710_DB")
	operation := os.Getenv("SCAVIUM_REVOCATION_4710_OPERATION")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	switch operation {
	case "activate":
		err = s.SetCampaignEnabled(context.Background(), "camp4710", true)
	case "revoke":
		err = s.SetFaucetTokenEnabled(context.Background(), "race4710", false)
	default:
		t.Fatalf("unknown operation %q", operation)
	}
	// An authority conflict or SQLite lock is acceptable; inconsistent persisted
	// state is not. Each child reports its own outcome to the parent.
	if err != nil {
		t.Logf("operation rejected: %v", err)
	}
	if os.Getenv("SCAVIUM_REVOCATION_4710_EXIT_AFTER_WRITE") == "1" {
		if err != nil {
			os.Exit(3)
		}
		os.Exit(0)
	}
}

func TestRevocation4710IndependentProcesses(t *testing.T) {
	if os.Getenv("SCAVIUM_REVOCATION_4710_CHILD") == "1" {
		return
	}
	s := openTempStore(t)
	var seq int
	var name, path string
	if err := s.db.QueryRow(`PRAGMA database_list`).Scan(&seq, &name, &path); err != nil {
		t.Fatal(err)
	}
	now := formatTime(time.Now().UTC())
	ctx := context.Background()
	if _, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,source,metadata,owner_address,created_at,updated_at) VALUES ('race4710','R','Race','native','',18,'1','1',1,'','','',?,?)`, now, now); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO campaigns (id,name,token_id,scope,enabled,created_at,updated_at) VALUES ('camp4710','Race campaign','race4710','public',0,?,?)`, now, now); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 12; i++ {
		if _, err := s.db.ExecContext(ctx, `UPDATE campaigns SET enabled=0 WHERE id='camp4710'`); err != nil {
			t.Fatal(err)
		}
		if _, err := s.db.ExecContext(ctx, `UPDATE faucet_tokens SET enabled=1 WHERE id='race4710'`); err != nil {
			t.Fatal(err)
		}
		start := make(chan struct{})
		var wg sync.WaitGroup
		failures := make(chan error, 2)
		for _, op := range []string{"activate", "revoke"} {
			wg.Add(1)
			go func(op string) {
				defer wg.Done()
				<-start
				cmd := exec.Command(os.Args[0], "-test.run=^TestRevocation4710Child$", "-test.v")
				cmd.Env = append(os.Environ(), "SCAVIUM_REVOCATION_4710_CHILD=1", "SCAVIUM_REVOCATION_4710_DB="+path, "SCAVIUM_REVOCATION_4710_OPERATION="+op)
				if output, err := cmd.CombinedOutput(); err != nil {
					failures <- fmt.Errorf("%s: %w: %s", op, err, strings.TrimSpace(string(output)))
				}
			}(op)
		}
		close(start)
		wg.Wait()
		close(failures)
		for err := range failures {
			t.Fatal(err)
		}
		var token, campaign int
		if err := s.db.QueryRowContext(ctx, `SELECT enabled FROM faucet_tokens WHERE id='race4710'`).Scan(&token); err != nil {
			t.Fatal(err)
		}
		if err := s.db.QueryRowContext(ctx, `SELECT enabled FROM campaigns WHERE id='camp4710'`).Scan(&campaign); err != nil {
			t.Fatal(err)
		}
		if token == 0 && campaign == 1 {
			t.Fatalf("iteration %d: revoked token with active campaign across processes", i)
		}
	}
}

// A child exits without running deferred Close after committing a revocation.
// A fresh process/connection must still see the revoked authority.
func TestRevocation4711AbruptExitAfterCommit(t *testing.T) {
	if os.Getenv("SCAVIUM_REVOCATION_4710_CHILD") == "1" {
		return
	}
	s := openTempStore(t)
	var seq int
	var name, path string
	if err := s.db.QueryRow(`PRAGMA database_list`).Scan(&seq, &name, &path); err != nil {
		t.Fatal(err)
	}
	now := formatTime(time.Now().UTC())
	ctx := context.Background()
	if _, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,source,metadata,owner_address,created_at,updated_at) VALUES ('race4710','R','Race','native','',18,'1','1',1,'','','',?,?)`, now, now); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO campaigns (id,name,token_id,scope,enabled,created_at,updated_at) VALUES ('camp4710','Race campaign','race4710','public',0,?,?)`, now, now); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestRevocation4710Child$")
	cmd.Env = append(os.Environ(), "SCAVIUM_REVOCATION_4710_CHILD=1", "SCAVIUM_REVOCATION_4710_DB="+path, "SCAVIUM_REVOCATION_4710_OPERATION=revoke", "SCAVIUM_REVOCATION_4710_EXIT_AFTER_WRITE=1")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("revoker process: %v: %s", err, out)
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	if err := reopened.SetCampaignEnabled(ctx, "camp4710", true); err == nil {
		t.Fatal("campaign activated after committed revocation and abrupt child exit")
	}
	var enabled int
	if err := reopened.db.QueryRowContext(ctx, `SELECT enabled FROM faucet_tokens WHERE id='race4710'`).Scan(&enabled); err != nil {
		t.Fatal(err)
	}
	if enabled != 0 {
		t.Fatal("revocation lost after child exit")
	}
}
