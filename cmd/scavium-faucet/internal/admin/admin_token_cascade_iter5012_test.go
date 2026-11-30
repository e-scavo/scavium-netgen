package admin

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// TestAdmin5012TokenCascadeContract verifies that ordinary dependent campaigns
// are disabled as one logical fallback transition, while owner-managed campaigns
// remain protected from a generic administrator's implicit revocation.
func TestAdmin5012TokenCascadeContract(t *testing.T) {
	ctx := context.Background()
	s := NewInMemoryAdminService()
	s.dynamicTokens["tok5012"] = domain.FaucetTokenCatalogEntry{ID: "tok5012", Enabled: true, UpdatedAt: time.Now().UTC()}
	s.campaigns["one"] = domain.Campaign{ID: "one", TokenID: "tok5012", Enabled: true, UpdatedAt: time.Now().UTC()}
	s.campaigns["other"] = domain.Campaign{ID: "other", TokenID: "different", Enabled: true}
	if err := s.DisableToken(ctx, "tok5012", "operator"); err != nil {
		t.Fatal(err)
	}
	if !s.dynamicTokens["tok5012"].UpdatedAt.Equal(s.campaigns["one"].UpdatedAt) {
		t.Fatal("cascade timestamp mismatch")
	}
	if s.dynamicTokens["tok5012"].Enabled || s.campaigns["one"].Enabled || !s.campaigns["other"].Enabled {
		t.Fatal("cascade or isolation failed")
	}
	entries, err := s.RecentAuditLog(ctx, 10)
	if err != nil || len(entries) != 1 || !strings.Contains(entries[0].Detail, "dependent_campaigns_disabled=1") {
		t.Fatalf("audit: %+v %v", entries, err)
	}
	// Iter5017: audit timestamps must retain the full monotonic nanosecond
	// version, not truncate to seconds when a token or campaign has a future
	// version. A truncated audit version breaks exact cross-layer provenance.
	auditVersion, parseErr := time.Parse(time.RFC3339Nano, entries[0].CreatedAt)
	if parseErr != nil || !auditVersion.Equal(s.dynamicTokens["tok5012"].UpdatedAt) {
		t.Fatalf("audit version differs from cascade: %q, %v", entries[0].CreatedAt, parseErr)
	}
	if err := s.DisableToken(ctx, "tok5012", "operator"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("replay: %v", err)
	}
	entries, _ = s.RecentAuditLog(ctx, 10)
	if len(entries) != 1 {
		t.Fatal("duplicate audit")
	}
	s.dynamicTokens["owner5012"] = domain.FaucetTokenCatalogEntry{ID: "owner5012", Enabled: true}
	s.campaigns["owner"] = domain.Campaign{ID: "owner", TokenID: "owner5012", Enabled: true, OwnerAddress: common.HexToAddress("0x1111111111111111111111111111111111111111")}
	if err := s.DisableToken(ctx, "owner5012", "operator"); !errors.Is(err, ErrInvalidCampaign) {
		t.Fatalf("owner guard: %v", err)
	}
	if !s.dynamicTokens["owner5012"].Enabled || !s.campaigns["owner"].Enabled {
		t.Fatal("owner mutation leaked")
	}
}
