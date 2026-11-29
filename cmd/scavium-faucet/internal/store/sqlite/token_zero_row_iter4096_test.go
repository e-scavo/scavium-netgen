package sqlite

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A rejected UPDATE must release its transaction before any diagnostic lookup.
// A single-connection pool exposes a self-deadlock in that path immediately.
func TestToken4096RejectedUpdateReleasesSingleConnection(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	s.db.SetMaxOpenConns(1)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	token, err := s.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "token4096", Symbol: "T96", Name: "Token", Type: domain.TokenTypeNative, Decimals: 18, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(100), Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.CreateCampaign(ctx, domain.Campaign{ID: "campaign4096", Name: "Active", TokenID: token.ID, Scope: domain.CampaignScopePublic, Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	token.Enabled = false
	_, err = s.UpdateFaucetTokenWithAudit(ctx, token, "operator")
	if err == nil || errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected immediate rejection, got %v", err)
	}
	got, err := s.GetFaucetToken(ctx, token.ID)
	if err != nil || !got.Enabled {
		t.Fatalf("token changed or connection held: %+v %v", got, err)
	}
	var count int
	if err = s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_audit_logs WHERE action='token_update' AND target=?", token.ID).Scan(&count); err != nil || count != 0 {
		t.Fatalf("unexpected audit: %d %v", count, err)
	}
}
