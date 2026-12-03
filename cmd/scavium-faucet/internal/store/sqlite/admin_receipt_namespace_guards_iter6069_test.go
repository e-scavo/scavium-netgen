package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// These receipts are permanent idempotency reservations. In SQLite, a DELETE,
// key move, or INSERT OR REPLACE can free that reservation without requiring
// the service to participate in the transaction. Replays alone cannot detect
// an absent receipt. Test all three legacy (non-owner) ledger namespaces.
func receiptGuardFixtures6069(t *testing.T, kind string) (*Store, string, string, string) {
	t.Helper()
	s := openTempStore(t)
	ctx := context.Background()
	switch kind {
	case "token":
		token := domain.FaucetTokenCatalogEntry{ID: "guard6069-token", Symbol: "GRD", Name: "guard", Type: domain.TokenTypeNative, Enabled: true, Source: "admin", AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(0)}
		if _, err := s.CreateFaucetTokenWithAuditKey(ctx, token, "guard6069", "key6069"); err != nil {
			t.Fatal(err)
		}
		return s, "admin_token_request_results", "actor='guard6069' AND request_key='key6069'", "actor='other-6069',request_key='other-key6069'"
	case "invitation":
		_, err := s.CreateCampaignWithAudit(ctx, domain.Campaign{ID: "guard6069-campaign", Name: "guard", Scope: domain.CampaignScopePublic, Enabled: true}, "guard6069")
		if err != nil {
			t.Fatal(err)
		}
		if _, err = s.CreateInvitationCodeWithAuditKey(ctx, domain.InvitationCode{Code: "guard6069-invite", CampaignID: "guard6069-campaign", MaxUses: 3, Enabled: true}, "guard6069", "key6069"); err != nil {
			t.Fatal(err)
		}
		return s, "admin_invitation_request_results", "actor='guard6069' AND request_key='key6069'", "actor='other-6069',request_key='other-key6069'"
	case "campaign":
		now := time.Now().UTC()
		_, err := s.CreateCampaign(ctx, domain.Campaign{ID: "guard6069-campaign", Name: "guard", Scope: domain.CampaignScopePublic, Enabled: true, CreatedAt: now, UpdatedAt: now})
		if err != nil {
			t.Fatal(err)
		}
		if err = s.DisableCampaignKey4399(ctx, "guard6069-campaign", "guard6069", "key6069"); err != nil {
			t.Fatal(err)
		}
		return s, "admin_campaign_mutation_results", "operation='disable' AND request_key='key6069'", "operation='update',request_key='other-key6069'"
	}
	t.Fatalf("unsupported fixture: %s", kind)
	return nil, "", "", ""
}

func TestAdminReceipt6069DeletionCannotFreePermanentKey(t *testing.T) {
	for _, kind := range []string{"token", "invitation", "campaign"} {
		t.Run(kind, func(t *testing.T) {
			s, table, selector, _ := receiptGuardFixtures6069(t, kind)
			defer s.Close()
			if _, err := s.db.ExecContext(context.Background(), "DELETE FROM "+table+" WHERE "+selector); err == nil {
				t.Fatalf("receipt in %s was deletable; committed key can be reused", table)
			}
		})
	}
}

func TestAdminReceipt6072IdentityCannotMovePermanentKey(t *testing.T) {
	for _, kind := range []string{"token", "invitation", "campaign"} {
		t.Run(kind, func(t *testing.T) {
			s, table, selector, changed := receiptGuardFixtures6069(t, kind)
			defer s.Close()
			if _, err := s.db.ExecContext(context.Background(), "UPDATE "+table+" SET "+changed+" WHERE "+selector); err == nil {
				t.Fatalf("receipt identity in %s moved; committed key can be reused", table)
			}
		})
	}
}

func TestAdminReceipt6075ReplaceCannotBypassDeletionGuard(t *testing.T) {
	for _, kind := range []string{"token", "invitation", "campaign"} {
		t.Run(kind, func(t *testing.T) {
			s, table, selector, _ := receiptGuardFixtures6069(t, kind)
			defer s.Close()
			// SQLite REPLACE resolves UNIQUE conflicts by implicit DELETE; a
			// DELETE trigger alone does not run with recursive_triggers=OFF.
			if _, err := s.db.ExecContext(context.Background(), "INSERT OR REPLACE INTO "+table+" SELECT * FROM "+table+" WHERE "+selector); err == nil {
				t.Fatalf("receipt in %s can be replaced without hitting DELETE guard", table)
			}
		})
	}
}
