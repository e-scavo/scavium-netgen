package admin

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
)

// TestAdmin4996AllowlistReplayParity mirrors SQLite's INSERT OR IGNORE:
// duplicate addresses are successful no-ops without an extra audit or note
// overwrite. The first entry remains the authoritative state.
func TestAdmin4996AllowlistReplayParity(t *testing.T) {
	ctx := context.Background()
	s := NewInMemoryAdminService()
	s.campaigns["camp4996"] = domain.Campaign{ID: "camp4996"}
	first := AllowlistAddRequest{CampaignID: "camp4996", Address: "0x1111111111111111111111111111111111111111", Note: "original"}
	if err := s.AddAllowlistEntry(ctx, first, "actor"); err != nil {
		t.Fatal(err)
	}
	second := first
	second.Note = "replacement"
	if err := s.AddAllowlistEntry(ctx, second, "actor"); err != nil {
		t.Fatal(err)
	}
	logs, err := s.RecentAuditLog(ctx, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(logs) != 1 {
		t.Fatalf("duplicate produced %d audit entries", len(logs))
	}
	for _, entry := range s.allowlist["camp4996"] {
		if entry.Note != "original" {
			t.Fatalf("duplicate overwrote note: %q", entry.Note)
		}
	}
	if len(s.allowlist["camp4996"]) != 1 {
		t.Fatalf("duplicate created %d entries", len(s.allowlist["camp4996"]))
	}
}
