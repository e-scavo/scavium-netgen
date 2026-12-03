package sqlite

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A damaged inserted receipt must not be reclassified as a historical no-op
// merely because the entry and receipt generation were forged together.
func TestAllowlist5999InsertedReceiptCannotBecomeNoOp(t *testing.T) {
	for _, drift := range []string{"backdated_generation", "backdated_without_origin"} {
		t.Run(drift, func(t *testing.T) {
			ctx := context.Background()
			s := openTempStore(t)
			if _, err := s.CreateCampaignWithAudit(ctx, domain.Campaign{ID: "campaign5999", Name: "Allow", Scope: domain.CampaignScopeAllowlist}, "operator"); err != nil {
				t.Fatal(err)
			}
			entry := domain.CampaignAllowlistEntry{CampaignID: "campaign5999", Address: common.HexToAddress("0x0000000000000000000000000000000000005999"), Note: "original"}
			call := func() error { return s.AddCampaignAllowlistEntryWithAuditKey(ctx, entry, "operator", "key5999") }
			if err := call(); err != nil {
				t.Fatal(err)
			}
			if err := call(); err != nil {
				t.Fatalf("baseline replay: %v", err)
			}
			if _, err := s.db.ExecContext(ctx, `DROP TRIGGER admin_allowlist_receipt_no_update`); err != nil {
				t.Fatal(err)
			}
			// Valid-looking older generation, no corresponding insertion at that time.
			older := "2020-01-01T00:00:00Z"
			if _, err := s.db.ExecContext(ctx, `UPDATE campaign_allowlist SET created_at=? WHERE campaign_id=? AND address=?`, older, entry.CampaignID, entry.Address.Hex()); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE admin_allowlist_request_results SET state_generation=? WHERE actor='operator' AND request_key='key5999'`, older); err != nil {
				t.Fatal(err)
			}
			if drift == "backdated_without_origin" {
				if _, err := s.db.ExecContext(ctx, `DELETE FROM admin_audit_logs WHERE action='campaign_allowlist_add' AND target=?`, entry.CampaignID); err != nil {
					t.Fatal(err)
				}
			}
			if err := call(); !errors.Is(err, ErrAllowlistReplayStateConflict) {
				t.Fatalf("forged inserted receipt recognized as no-op: %v", err)
			}
		})
	}
}
