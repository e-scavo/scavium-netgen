package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestAllowlist1403ServerChronologyAndAtomicAudit(t *testing.T) {
	for _, delta := range []time.Duration{-365 * 24 * time.Hour, 365 * 24 * time.Hour} {
		t.Run(delta.String(), func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			_, err := s.CreateCampaignWithAudit(ctx, domain.Campaign{ID: "allow-1403", Name: "test", Scope: domain.CampaignScopeAllowlist}, "admin")
			if err != nil {
				t.Fatal(err)
			}
			addr := common.HexToAddress("0x0000000000000000000000000000000000001403")
			before := time.Now().UTC().Add(-time.Second)
			if err := s.AddCampaignAllowlistEntryWithAudit(ctx, domain.CampaignAllowlistEntry{CampaignID: "allow-1403", Address: addr, CreatedAt: time.Now().UTC().Add(delta)}, "admin"); err != nil {
				t.Fatal(err)
			}
			var entryTime, auditTime string
			if err := s.db.QueryRowContext(ctx, `SELECT created_at FROM campaign_allowlist WHERE campaign_id=? AND address=?`, "allow-1403", addr.Hex()).Scan(&entryTime); err != nil {
				t.Fatal(err)
			}
			if err := s.db.QueryRowContext(ctx, `SELECT created_at FROM admin_audit_logs WHERE action='campaign_allowlist_add' AND target=?`, "allow-1403").Scan(&auditTime); err != nil {
				t.Fatal(err)
			}
			at, err := time.Parse(time.RFC3339Nano, entryTime)
			if err != nil {
				t.Fatal(err)
			}
			if at.Before(before) || at.After(time.Now().UTC().Add(time.Second)) {
				t.Fatalf("forged allowlist chronology: %s", entryTime)
			}
			if entryTime != auditTime {
				t.Fatalf("entry/audit timestamps differ: %s / %s", entryTime, auditTime)
			}
		})
	}
}
