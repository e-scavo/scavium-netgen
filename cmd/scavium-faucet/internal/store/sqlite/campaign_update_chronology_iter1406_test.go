package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter1405: an audited admin edit must not accept a caller-supplied timestamp,
// and the audit event must identify the same server-side mutation instant.
func TestCampaignUpdate1405RejectsForgedAuditChronology(t *testing.T) {
	for _, delta := range []time.Duration{-365 * 24 * time.Hour, 365 * 24 * time.Hour} {
		t.Run(delta.String(), func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			created, err := s.CreateCampaignWithAudit(ctx, domain.Campaign{ID: "update-1405", Name: "before", Scope: domain.CampaignScopePublic}, "admin")
			if err != nil {
				t.Fatal(err)
			}
			created.Name = "after"
			created.UpdatedAt = time.Now().UTC().Add(delta)
			before := time.Now().UTC().Add(-time.Second)
			got, err := s.UpdateCampaignWithAudit(ctx, created, "admin")
			if err != nil {
				t.Fatal(err)
			}
			if got.UpdatedAt.Before(before) || got.UpdatedAt.After(time.Now().UTC().Add(time.Second)) {
				t.Fatalf("untrusted timestamp persisted: %v", got.UpdatedAt)
			}
			var audited string
			if err := s.db.QueryRowContext(ctx, `SELECT created_at FROM admin_audit_logs WHERE action='campaign_update' AND target=? ORDER BY id DESC LIMIT 1`, created.ID).Scan(&audited); err != nil {
				t.Fatal(err)
			}
			if audited != formatTime(got.UpdatedAt) {
				t.Fatalf("audit/mutation mismatch %q vs %q", audited, formatTime(got.UpdatedAt))
			}
			if !got.CreatedAt.Equal(created.CreatedAt) {
				t.Fatalf("creation changed: %v vs %v", got.CreatedAt, created.CreatedAt)
			}
		})
	}
}

// Iter1406: owner edits and their audit rows share one server timestamp.
// This also protects against a future refactor reintroducing two independent
// time.Now calls, which could produce different evidence for one SQL commit.
func TestOwnerCampaignUpdate1406SharesAuditChronology(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	owner := common.HexToAddress("0x0000000000000000000000000000000000001406")
	now := time.Now().UTC()
	_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES ('t1406','T1406','Test','erc20','0x0000000000000000000000000000000000000001',18,'1','0',1,?,'wallet_registration','',?,?)`, owner.Hex(), formatTime(now), formatTime(now))
	if err != nil {
		t.Fatal(err)
	}
	c, err := s.CreateOwnerCampaignWithAudit(ctx, owner, domain.Campaign{ID: "c1406", Name: "before", TokenID: "t1406", Scope: domain.CampaignScopePublic}, "owner")
	if err != nil {
		t.Fatal(err)
	}
	c.Name = "after"
	c.UpdatedAt = now.Add(365 * 24 * time.Hour)
	before := time.Now().UTC().Add(-time.Second)
	got, err := s.UpdateOwnerCampaignWithAudit(ctx, owner, c, "owner")
	if err != nil {
		t.Fatal(err)
	}
	if got.UpdatedAt.Before(before) || got.UpdatedAt.After(time.Now().UTC().Add(time.Second)) {
		t.Fatalf("untrusted owner timestamp persisted: %v", got.UpdatedAt)
	}
	var audited string
	if err := s.db.QueryRowContext(ctx, `SELECT created_at FROM admin_audit_logs WHERE action='campaign_update' AND target=? ORDER BY id DESC LIMIT 1`, c.ID).Scan(&audited); err != nil {
		t.Fatal(err)
	}
	if audited != formatTime(got.UpdatedAt) {
		t.Fatalf("owner audit/mutation mismatch %q vs %q", audited, formatTime(got.UpdatedAt))
	}
}

// Iter1407: a successful, on-chain-revalidated activation must produce an
// audit event with the exact same server timestamp as the enabled campaign.
func TestCampaignActivation1407SharesAuditChronology(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	tokenID, _, owner := setupActivationToken(t, s)
	rpc := activationRPC{owner: owner, chainID: 31337}
	if err := s.RevalidateAndEnableToken(ctx, tokenID, "operator", rpc, 31337, 2, common.Hash{}); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	c, err := s.CreateCampaign(ctx, domain.Campaign{ID: "activation-1407", Name: "test", TokenID: tokenID, Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.RevalidateAndEnableCampaign(ctx, c.ID, "operator", rpc, 31337, 2, common.Hash{}); err != nil {
		t.Fatal(err)
	}
	var updated, audited string
	if err := s.db.QueryRowContext(ctx, `SELECT updated_at FROM campaigns WHERE id=?`, c.ID).Scan(&updated); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT created_at FROM admin_audit_logs WHERE action='campaign_enable_authority_revalidated' AND target=?`, c.ID).Scan(&audited); err != nil {
		t.Fatal(err)
	}
	if updated != audited {
		t.Fatalf("authority activation audit mismatch: %q / %q", updated, audited)
	}
}
