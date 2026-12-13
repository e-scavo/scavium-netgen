package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestOwnerCampaign4145DurableRequestKeyReplay(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	owner := common.HexToAddress("0xabcdef000000000000000000000000000000abcd")
	now := formatTime(time.Now().UTC())
	_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES (?,?,?,'erc20','0x0000000000000000000000000000000000000001',18,'1','0',1,?,'wallet_registration','',?,?)`, "token4145", "TOK", "Token", owner.Hex(), now, now)
	if err != nil {
		t.Fatal(err)
	}
	c := domain.Campaign{ID: "campaign4145", Name: "original", TokenID: "token4145", Scope: domain.CampaignScopePublic, Enabled: true}
	created, err := s.CreateOwnerCampaignWithAudit(ctx, owner, c, "owner")
	if err != nil {
		t.Fatal(err)
	}
	old := formatTime(created.UpdatedAt)
	c.Name = "revision"
	first, err := s.UpdateOwnerCampaignWithAuditCASKey(ctx, owner, c, "owner", old, "request4145")
	if err != nil {
		t.Fatal(err)
	}
	// A response lost after commit must replay the original result, despite stale CAS.
	c.CreatedAt = time.Now().Add(-time.Hour)
	c.UpdatedAt = time.Now().Add(time.Hour)
	replay, err := s.UpdateOwnerCampaignWithAuditCASKey(ctx, owner, c, "owner", old, "request4145")
	if err != nil {
		t.Fatal(err)
	}
	if !replay.UpdatedAt.Equal(first.UpdatedAt) || replay.Name != first.Name {
		t.Fatalf("replay changed result: %+v %+v", first, replay)
	}
	c.Name = "different"
	if _, err := s.UpdateOwnerCampaignWithAuditCASKey(ctx, owner, c, "owner", old, "request4145"); !errors.Is(err, ErrCampaignRequestKeyConflict) {
		t.Fatalf("different payload: %v", err)
	}
	c.Name = "revision"
	if _, err := s.UpdateOwnerCampaignWithAuditCASKey(ctx, owner, c, "owner", old, "other-key"); !errors.Is(err, ErrCampaignVersionConflict) {
		t.Fatalf("stale different key: %v", err)
	}
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='campaign_update' AND target=?`, c.ID).Scan(&n); err != nil || n != 1 {
		t.Fatalf("audit=%d %v", n, err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM owner_campaign_request_results WHERE owner_address=?`, owner.Hex()).Scan(&n); err != nil || n != 1 {
		t.Fatalf("ledger=%d %v", n, err)
	}
	// A transferred campaign must not be replayed to the former owner.
	newOwner := common.HexToAddress("0x1234500000000000000000000000000000001234")
	if _, err := s.db.ExecContext(ctx, `UPDATE campaigns SET owner_address=? WHERE id=?`, newOwner.Hex(), c.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.UpdateOwnerCampaignWithAuditCASKey(ctx, owner, c, "owner", old, "request4145"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("replay after transfer: %v", err)
	}
}
