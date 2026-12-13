package httpapi

import (
	"context"
	"math/big"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"strings"
	"sync"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
)

// Iter3724: concurrent HTTP approval and administrative budget reduction
// cannot both commit if the resulting budget would be below accepted usage.
func TestClaim3724HTTPApprovalRacesAdministrativeBudgetReduction(t *testing.T) {
	for _, audited := range []bool{false, true} {
		for attempt := 0; attempt < 6; attempt++ {
			ctx := context.Background()
			db, err := testfixture.Open(t, filepath.Join(t.TempDir(), "race.db"))
			if err != nil {
				t.Fatal(err)
			}
			now := time.Now().UTC()
			campaign, err := db.CreateCampaign(ctx, domain.Campaign{ID: "http-race-3724", Name: "HTTP race", TokenID: "native", Scope: domain.CampaignScopePublic, BudgetWei: big.NewInt(10), Enabled: true, CreatedAt: now, UpdatedAt: now})
			if err != nil {
				t.Fatal(err)
			}
			cfg := config.Config{FaucetMode: "active", DefaultTokenID: "native", Tokens: []config.TokenConfig{{ID: "native", Symbol: "SCAV", Type: domain.TokenTypeNative, Decimals: 18, AmountWei: big.NewInt(7), DailyBudgetWei: big.NewInt(100)}}, DailyBudgetWei: big.NewInt(100), RateLimitAddrPerDay: 100}
			svc := faucet.NewPersistentReadServiceWithClock(cfg, db, db, db, func() time.Time { return time.Now().UTC() })
			svc.SetCampaignStore(db)
			handler := NewHandler(Dependencies{ReadService: svc})
			start := make(chan struct{})
			var wg sync.WaitGroup
			var status int
			var adminErr error
			wg.Add(2)
			go func() {
				defer wg.Done()
				<-start
				req := httptest.NewRequest(http.MethodPost, "/api/v1/claim", strings.NewReader(`{"address":"0x52908400098527886E0F7030069857D2E4169EE7","token_id":"native","campaign_id":"http-race-3724"}`))
				req.Header.Set("Content-Type", "application/json")
				req.Header.Set(idempotencyKeyHeader, "http-race-3724-key")
				rec := httptest.NewRecorder()
				handler.ServeHTTP(rec, req)
				status = rec.Code
			}()
			go func() {
				defer wg.Done()
				<-start
				edit := campaign
				edit.BudgetWei = big.NewInt(5)
				if audited {
					_, adminErr = db.UpdateCampaignWithAudit(ctx, edit, "operator")
				} else {
					_, adminErr = db.UpdateCampaign(ctx, edit)
				}
			}()
			close(start)
			wg.Wait()
			current, err := db.GetCampaign(ctx, campaign.ID)
			if err != nil {
				t.Fatal(err)
			}
			if status == http.StatusAccepted && adminErr == nil {
				t.Fatalf("audited=%v attempt=%d: both HTTP approval and reduction committed", audited, attempt)
			}
			if status == http.StatusAccepted && current.BudgetWei.Cmp(big.NewInt(7)) < 0 {
				t.Fatalf("audited=%v attempt=%d: accepted claim with budget %s", audited, attempt, current.BudgetWei)
			}
			if err := db.Close(); err != nil {
				t.Fatal(err)
			}
		}
	}
}

// Iter3725: a completed administrative reduction must be visible to subsequent
// HTTP approvals, while a rejected reduction must preserve approved usage.
func TestClaim3725HTTPObservesCompletedAdministrativeReduction(t *testing.T) {
	for _, audited := range []bool{false, true} {
		ctx := context.Background()
		db, err := testfixture.Open(t, filepath.Join(t.TempDir(), "ordered.db"))
		if err != nil {
			t.Fatal(err)
		}
		now := time.Now().UTC()
		campaign, err := db.CreateCampaign(ctx, domain.Campaign{ID: "http-ordered-3725", Name: "Ordered", TokenID: "native", Scope: domain.CampaignScopePublic, BudgetWei: big.NewInt(10), Enabled: true, CreatedAt: now, UpdatedAt: now})
		if err != nil {
			t.Fatal(err)
		}
		cfg := config.Config{FaucetMode: "active", DefaultTokenID: "native", Tokens: []config.TokenConfig{{ID: "native", Symbol: "SCAV", Type: domain.TokenTypeNative, Decimals: 18, AmountWei: big.NewInt(7), DailyBudgetWei: big.NewInt(100)}}, DailyBudgetWei: big.NewInt(100), RateLimitAddrPerDay: 100}
		svc := faucet.NewPersistentReadServiceWithClock(cfg, db, db, db, func() time.Time { return time.Now().UTC() })
		svc.SetCampaignStore(db)
		handler := NewHandler(Dependencies{ReadService: svc})
		edit := campaign
		edit.BudgetWei = big.NewInt(5)
		if audited {
			_, err = db.UpdateCampaignWithAudit(ctx, edit, "operator")
		} else {
			_, err = db.UpdateCampaign(ctx, edit)
		}
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(http.MethodPost, "/api/v1/claim", strings.NewReader(`{"address":"0x52908400098527886E0F7030069857D2E4169EE7","token_id":"native","campaign_id":"http-ordered-3725"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set(idempotencyKeyHeader, "http-ordered-3725-key")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code == http.StatusAccepted {
			t.Fatalf("audited=%v: HTTP approval bypassed reduced budget: %s", audited, rec.Body.String())
		}
		got, err := db.GetCampaign(ctx, campaign.ID)
		if err != nil {
			t.Fatal(err)
		}
		if got.BudgetWei.Cmp(big.NewInt(5)) != 0 {
			t.Fatalf("audited=%v: budget changed: %s", audited, got.BudgetWei)
		}
		if err := db.Close(); err != nil {
			t.Fatal(err)
		}
	}
}
