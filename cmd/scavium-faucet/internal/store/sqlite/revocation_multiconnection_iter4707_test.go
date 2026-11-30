package sqlite

import (
	"context"
	"sync"
	"testing"
	"time"
)

// Separate SQLite pools simulate independent faucet processes sharing one WAL database.
func TestRevocation4707IndependentConnections(t *testing.T) {
	first := openTempStore(t)
	var seq int
	var name, path string
	if err := first.db.QueryRow(`PRAGMA database_list`).Scan(&seq, &name, &path); err != nil {
		t.Fatal(err)
	}
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	ctx := context.Background()
	now := formatTime(time.Now().UTC())
	if _, err = first.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,source,metadata,owner_address,created_at,updated_at) VALUES ('race4707','R','Race','native','',18,'1','1',1,'','','',?,?)`, now, now); err != nil {
		t.Fatal(err)
	}
	if _, err = first.db.ExecContext(ctx, `INSERT INTO campaigns (id,name,token_id,scope,enabled,created_at,updated_at) VALUES ('camp4707','Race campaign','race4707','public',0,?,?)`, now, now); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 30; i++ {
		if _, err = first.db.ExecContext(ctx, `UPDATE campaigns SET enabled=0 WHERE id='camp4707'`); err != nil {
			t.Fatal(err)
		}
		if _, err = first.db.ExecContext(ctx, `UPDATE faucet_tokens SET enabled=1 WHERE id='race4707'`); err != nil {
			t.Fatal(err)
		}
		start := make(chan struct{})
		var wg sync.WaitGroup
		wg.Add(2)
		go func() { defer wg.Done(); <-start; _ = first.SetCampaignEnabled(ctx, "camp4707", true) }()
		go func() { defer wg.Done(); <-start; _ = second.SetFaucetTokenEnabled(ctx, "race4707", false) }()
		close(start)
		wg.Wait()
		var token, campaign int
		if err = second.db.QueryRowContext(ctx, `SELECT enabled FROM faucet_tokens WHERE id='race4707'`).Scan(&token); err != nil {
			t.Fatal(err)
		}
		if err = first.db.QueryRowContext(ctx, `SELECT enabled FROM campaigns WHERE id='camp4707'`).Scan(&campaign); err != nil {
			t.Fatal(err)
		}
		if token == 0 && campaign == 1 {
			t.Fatalf("iteration %d: revoked token has active campaign", i)
		}
	}
}

// A fresh connection must observe a revocation and refuse stale activation.
func TestRevocation4708ReopenAndRejectStaleActivation(t *testing.T) {
	first := openTempStore(t)
	var seq int
	var name, path string
	if err := first.db.QueryRow(`PRAGMA database_list`).Scan(&seq, &name, &path); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	now := formatTime(time.Now().UTC())
	if _, err := first.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,source,metadata,owner_address,created_at,updated_at) VALUES ('race4708','R','Race','native','',18,'1','1',1,'','','',?,?)`, now, now); err != nil {
		t.Fatal(err)
	}
	if _, err := first.db.ExecContext(ctx, `INSERT INTO campaigns (id,name,token_id,scope,enabled,created_at,updated_at) VALUES ('camp4708','Race campaign','race4708','public',0,?,?)`, now, now); err != nil {
		t.Fatal(err)
	}
	if err := first.SetFaucetTokenEnabled(ctx, "race4708", false); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	if err := reopened.SetCampaignEnabled(ctx, "camp4708", true); err == nil {
		t.Fatal("stale activation accepted after reopening database")
	}
	var active int
	if err := reopened.db.QueryRowContext(ctx, `SELECT enabled FROM campaigns WHERE id='camp4708'`).Scan(&active); err != nil {
		t.Fatal(err)
	}
	if active != 0 {
		t.Fatal("campaign activated after token revocation")
	}
	if err := reopened.SetFaucetTokenEnabled(ctx, "race4708", true); err != nil {
		t.Fatal(err)
	}
	if err := reopened.SetCampaignEnabled(ctx, "camp4708", true); err != nil {
		t.Fatal(err)
	}
}
