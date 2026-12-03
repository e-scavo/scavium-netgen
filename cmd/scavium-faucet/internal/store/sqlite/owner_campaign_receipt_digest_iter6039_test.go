package sqlite

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A v2 disable snapshot and SQLite row can be forged together without changing
// the original audit. New receipts need an independently stored digest.
func TestOwnerCampaign6039DisableReceiptRejectsCoordinatedRowAndJSONDrift(t *testing.T) {
	ctx := context.Background()
	s := openTempStore(t)
	defer s.Close()
	owner, requested := ownerCampaignSeed6025(t, s, "6039disable")
	if _, err := s.CreateOwnerCampaignWithAudit(ctx, owner, requested, "owner"); err != nil {
		t.Fatal(err)
	}
	key := "disable-6039"
	if err := s.DisableOwnerCampaignWithAuditKey(ctx, owner, requested.ID, "owner", key); err != nil {
		t.Fatal(err)
	}
	if err := s.DisableOwnerCampaignWithAuditKey(ctx, owner, requested.ID, "owner", key); err != nil {
		t.Fatalf("valid replay: %v", err)
	}
	var body string
	if err := s.db.QueryRowContext(ctx, `SELECT result_json FROM owner_campaign_request_results WHERE request_key=?`, key).Scan(&body); err != nil {
		t.Fatal(err)
	}
	var receipt ownerCampaignDisableReceipt5858
	if err := json.Unmarshal([]byte(body), &receipt); err != nil {
		t.Fatal(err)
	}
	if receipt.Campaign == nil {
		t.Fatal("expected v2 snapshot")
	}
	receipt.Campaign.Name = "forged together"
	mutated, err := json.Marshal(receipt)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE campaigns SET name=? WHERE id=?`, receipt.Campaign.Name, requested.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE owner_campaign_request_results SET result_json=? WHERE request_key=?`, string(mutated), key); err != nil {
		t.Fatal(err)
	}
	if err := s.DisableOwnerCampaignWithAuditKey(ctx, owner, requested.ID, "owner", key); !errors.Is(err, ErrCampaignDisableReplayStale4431) {
		t.Fatalf("forged disable replay: %v", err)
	}
}

// An unchanged CAS update has no own audit row. The original mutation audit
// must not license a forged row plus a matching (replaced) replay JSON.
func TestOwnerCampaign6042NoopReceiptRejectsCoordinatedChronologyDrift(t *testing.T) {
	ctx := context.Background()
	s := openTempStore(t)
	defer s.Close()
	owner, requested := ownerCampaignSeed6025(t, s, "6042noop")
	created, err := s.CreateOwnerCampaignWithAudit(ctx, owner, requested, "owner")
	if err != nil {
		t.Fatal(err)
	}
	key := "noop-6042"
	if _, err = s.UpdateOwnerCampaignWithAuditCASKey(ctx, owner, requested, "owner", formatTime(created.UpdatedAt), key); err != nil {
		t.Fatal(err)
	}
	if _, err = s.UpdateOwnerCampaignWithAuditCASKey(ctx, owner, requested, "owner", formatTime(created.UpdatedAt), key); err != nil {
		t.Fatalf("valid replay: %v", err)
	}
	var body string
	if err = s.db.QueryRowContext(ctx, `SELECT result_json FROM owner_campaign_request_results WHERE request_key=?`, key).Scan(&body); err != nil {
		t.Fatal(err)
	}
	var c domain.Campaign
	if err = json.Unmarshal([]byte(body), &c); err != nil {
		t.Fatal(err)
	}
	forgedAt := c.CreatedAt.Add(-24 * time.Hour)
	c.CreatedAt = forgedAt
	modified, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE campaigns SET created_at=? WHERE id=?`, formatTime(forgedAt), requested.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE owner_campaign_request_results SET result_json=? WHERE request_key=?`, string(modified), key); err != nil {
		t.Fatal(err)
	}
	if _, err = s.UpdateOwnerCampaignWithAuditCASKey(ctx, owner, requested, "owner", formatTime(created.UpdatedAt), key); !errors.Is(err, ErrCampaignVersionConflict) {
		t.Fatalf("forged no-op replay: %v", err)
	}
}
