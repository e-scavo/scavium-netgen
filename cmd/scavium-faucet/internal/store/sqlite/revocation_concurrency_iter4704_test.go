package sqlite

import (
	"context"
	"sync"
	"testing"
	"time"
)

// A catalog revocation racing with campaign activation must not leave an
// enabled campaign pointing to a disabled catalog token.
func TestRevocation4704ConcurrentCampaignActivation(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := formatTime(time.Now().UTC())
	_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,source,metadata,owner_address,created_at,updated_at) VALUES ('race4704','R','Race','native','',18,'1','1',1,'','','',?,?)`, now, now)
	if err != nil {
		t.Fatal(err)
	}
	// Build a disabled campaign through the normal persistent API to preserve
	// all campaign constraints and audit expectations.
	_, err = s.db.ExecContext(ctx, `INSERT INTO campaigns (id,name,token_id,scope,enabled,created_at,updated_at) VALUES ('camp4704','Race campaign','race4704','public',0,?,?)`, now, now)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 20; i++ {
		if _, err = s.db.ExecContext(ctx, `UPDATE faucet_tokens SET enabled=1 WHERE id='race4704'`); err != nil {
			t.Fatal(err)
		}
		if _, err = s.db.ExecContext(ctx, `UPDATE campaigns SET enabled=0 WHERE id='camp4704'`); err != nil {
			t.Fatal(err)
		}
		start := make(chan struct{})
		var wg sync.WaitGroup
		wg.Add(2)
		go func() { defer wg.Done(); <-start; _ = s.SetCampaignEnabled(ctx, "camp4704", true) }()
		go func() { defer wg.Done(); <-start; _ = s.SetFaucetTokenEnabled(ctx, "race4704", false) }()
		close(start)
		wg.Wait()
		var tokenEnabled, campaignEnabled int
		if err = s.db.QueryRowContext(ctx, `SELECT enabled FROM faucet_tokens WHERE id='race4704'`).Scan(&tokenEnabled); err != nil {
			t.Fatal(err)
		}
		if err = s.db.QueryRowContext(ctx, `SELECT enabled FROM campaigns WHERE id='camp4704'`).Scan(&campaignEnabled); err != nil {
			t.Fatal(err)
		}
		if tokenEnabled == 0 && campaignEnabled == 1 {
			t.Fatalf("iteration %d: enabled campaign with revoked token", i)
		}
	}
}

// A revoked catalog token cannot be used to reactivate an existing campaign;
// revocation itself is denied while that campaign remains enabled.
func TestRevocation4705LifecycleInterlock(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := formatTime(time.Now().UTC())
	_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,source,metadata,owner_address,created_at,updated_at) VALUES ('race4705','R','Race','native','',18,'1','1',1,'','','',?,?)`, now, now)
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO campaigns (id,name,token_id,scope,enabled,created_at,updated_at) VALUES ('camp4705','Race campaign','race4705','public',0,?,?)`, now, now)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.SetCampaignEnabled(ctx, "camp4705", true); err != nil {
		t.Fatalf("enable campaign: %v", err)
	}
	if err = s.SetFaucetTokenEnabled(ctx, "race4705", false); err == nil {
		t.Fatal("revoked token while campaign enabled")
	}
	if err = s.SetCampaignEnabled(ctx, "camp4705", false); err != nil {
		t.Fatalf("disable campaign: %v", err)
	}
	if err = s.SetFaucetTokenEnabled(ctx, "race4705", false); err != nil {
		t.Fatalf("revoke after disable: %v", err)
	}
	if err = s.SetCampaignEnabled(ctx, "camp4705", true); err == nil {
		t.Fatal("reactivated campaign with revoked token")
	}
	if err = s.SetFaucetTokenEnabled(ctx, "race4705", true); err != nil {
		t.Fatalf("restore token: %v", err)
	}
	if err = s.SetCampaignEnabled(ctx, "camp4705", true); err != nil {
		t.Fatalf("restore campaign: %v", err)
	}
}
