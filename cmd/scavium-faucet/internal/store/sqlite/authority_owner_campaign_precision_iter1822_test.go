package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// The SQL julianday() schedule predicate rounded one-nanosecond intervals to
// the same millisecond, rejecting an otherwise valid schedule. The two
// authoritative checks are now performed in Go before mutation and commit.
func TestOwnerCampaign1822OneNanosecondScheduleCreateAndUpdate(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	owner := common.HexToAddress("0x0000000000000000000000000000000000001822")
	now := time.Now().UTC()
	_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id, symbol, name, token_type, token_address, decimals, amount_wei, daily_budget_wei, enabled, owner_address, source, metadata, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, 1, ?, ?, ?, ?, ?)`, "t1822", "T1822", "Test", "erc20", "0x0000000000000000000000000000000000000001", 18, "1", "0", owner.Hex(), "wallet_registration", "", formatTime(now), formatTime(now))
	if err != nil {
		t.Fatal(err)
	}
	zone := time.FixedZone("minus-five", -5*3600)
	start := now.Add(2 * time.Hour).In(zone)
	end := start.Add(time.Nanosecond)
	c := domain.Campaign{ID: "c1822", Name: "precision", TokenID: "t1822", Scope: domain.CampaignScopePublic, Enabled: true, StartsAt: &start, EndsAt: &end}
	created, err := s.CreateOwnerCampaignWithAudit(ctx, owner, c, "owner")
	if err != nil {
		t.Fatalf("one-nanosecond schedule creation rejected: %v", err)
	}
	if !created.Enabled {
		t.Fatal("created campaign unexpectedly disabled")
	}
	c.Name = "precision-update"
	updated, err := s.UpdateOwnerCampaignWithAudit(ctx, owner, c, "owner")
	if err != nil {
		t.Fatalf("one-nanosecond schedule update rejected: %v", err)
	}
	if updated.Name != c.Name {
		t.Fatalf("update not persisted: %+v", updated)
	}
	// Invalid order remains fail-closed and must not change the stored row.
	badStart := end.Add(time.Nanosecond)
	c.StartsAt = &badStart
	if _, err := s.UpdateOwnerCampaignWithAudit(ctx, owner, c, "owner"); err == nil {
		t.Fatal("reversed schedule accepted")
	}
}
