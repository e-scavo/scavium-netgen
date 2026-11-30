package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestCampaign4624RollbackPreservesIdempotencyReceipts(t *testing.T) {
	for _, kind := range []string{"mutation", "allowlist"} {
		t.Run(kind, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			now := time.Now().UTC()
			id := "campaign4624_" + kind
			if _, err := s.CreateCampaign(ctx, domain.Campaign{ID: id, Name: "Receipt protected", Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now}); err != nil {
				t.Fatal(err)
			}
			var err error
			switch kind {
			case "mutation":
				_, err = s.db.ExecContext(ctx, `INSERT INTO admin_campaign_mutation_results(operation,request_key,campaign_id,actor,created_at) VALUES('disable',?,?,?,?)`, "receipt4624", id, "admin", formatTime(now))
			case "allowlist":
				_, err = s.db.ExecContext(ctx, `INSERT INTO admin_allowlist_request_results(actor,request_key,request_hash,campaign_id,address,note,created_at) VALUES(?,?,?,?,?,?,?)`, "admin", "receipt4624", "hash", id, "0x0000000000000000000000000000000000000001", "", formatTime(now))
			}
			if err != nil {
				t.Fatal(err)
			}
			if err = s.DeleteCampaign(ctx, id); !errors.Is(err, ErrNotFound) {
				t.Fatalf("receipt must protect campaign: %v", err)
			}
			if _, err = s.GetCampaign(ctx, id); err != nil {
				t.Fatalf("campaign lost: %v", err)
			}
		})
	}
}
